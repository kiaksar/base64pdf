package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

//go:embed web/index.html
var webFS embed.FS

const (
	maxPDFBytes    = 100 << 20 // 100 MiB
	maxBase64Bytes = 150 << 20 // 150 MiB
)

func main() {
	if len(os.Args) > 1 {
		if err := runCLI(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := runServer("127.0.0.1:0", true); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func runCLI(args []string) error {
	cmd := strings.ToLower(args[0])
	switch cmd {
	case "encode":
		fs := flag.NewFlagSet("encode", flag.ContinueOnError)
		outPath := fs.String("o", "", "Output text file path (default: prints to stdout)")
		dataURI := fs.Bool("data-uri", false, "Prefix output with data:application/pdf;base64,")
		if err := fs.Parse(reorderFlags(args[1:])); err != nil {
			return err
		}
		if fs.NArg() < 1 {
			return errors.New("usage: base64pdf encode <input.pdf> [-o output.txt] [--data-uri]")
		}
		inPath := fs.Arg(0)
		pdfBytes, err := os.ReadFile(inPath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", inPath, err)
		}
		encoded, err := encodePDFToBase64(pdfBytes, *dataURI)
		if err != nil {
			return err
		}
		if *outPath == "" {
			fmt.Println(encoded)
			return nil
		}
		if err := os.WriteFile(*outPath, []byte(encoded), 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", *outPath, err)
		}
		fmt.Fprintf(os.Stderr, "Wrote %d Base64 characters to %s\n", len(encoded), *outPath)
		return nil

	case "decode":
		fs := flag.NewFlagSet("decode", flag.ContinueOnError)
		outPath := fs.String("o", "", "Output PDF file path (default: <input>.pdf)")
		if err := fs.Parse(reorderFlags(args[1:])); err != nil {
			return err
		}
		if fs.NArg() < 1 {
			return errors.New("usage: base64pdf decode <input.txt> [-o output.pdf]")
		}
		inPath := fs.Arg(0)
		rawBytes, err := os.ReadFile(inPath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", inPath, err)
		}
		pdfBytes, err := decodeBase64PDF(string(rawBytes))
		if err != nil {
			return err
		}
		target := *outPath
		if target == "" {
			base := strings.TrimSuffix(inPath, filepath.Ext(inPath))
			target = base + ".pdf"
			if target == inPath {
				target = inPath + ".pdf"
			}
		}
		if target == "-" {
			_, err := os.Stdout.Write(pdfBytes)
			return err
		}
		if err := os.WriteFile(target, pdfBytes, 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", target, err)
		}
		fmt.Fprintf(os.Stderr, "Wrote %d PDF bytes to %s\n", len(pdfBytes), target)
		return nil

	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		port := fs.Int("port", 0, "Port to listen on (default: random free port)")
		noBrowser := fs.Bool("no-browser", false, "Do not open the browser automatically")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		addr := fmt.Sprintf("127.0.0.1:%d", *port)
		return runServer(addr, !*noBrowser)

	case "-h", "--help", "help":
		printUsage()
		return nil

	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

// reorderFlags moves flag arguments before positional arguments so Go's flag package
// accepts both `encode file.pdf -o out.txt` and `encode -o out.txt file.pdf`.
func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && a != "--data-uri" && a != "-data-uri" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func printUsage() {
	fmt.Println(`Base64 <-> PDF Offline Converter

Usage:
  base64pdf                                       Start offline Web UI in your browser
  base64pdf encode <input.pdf> [-o out.txt] [--data-uri]
                                                  Convert a PDF file to Base64
  base64pdf decode <input.txt> [-o out.pdf]       Convert a Base64 text file to PDF
  base64pdf serve [--port 8080] [--no-browser]    Start the local Web UI server`)
}

func runServer(addr string, openBrowser bool) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://%s", ln.Addr().String())

	shutdownCh := make(chan struct{})
	mux := newRouter(func() {
		select {
		case <-shutdownCh:
		default:
			close(shutdownCh)
		}
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("Base64 <-> PDF Offline Tool running at %s\n", url)
	fmt.Println("Press Ctrl+C or click 'Stop Server' in the web UI to exit.")

	if openBrowser {
		go func() {
			time.Sleep(150 * time.Millisecond)
			_ = launchBrowser(url)
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigCh:
	case <-shutdownCh:
		time.Sleep(150 * time.Millisecond)
	case err := <-errCh:
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func newRouter(onShutdown func()) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := webFS.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "UI asset missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("POST /api/encode", handleEncode)
	mux.HandleFunc("POST /api/decode", handleDecode)
	mux.HandleFunc("POST /api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
		if onShutdown != nil {
			go onShutdown()
		}
	})

	return mux
}

func handleEncode(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPDFBytes+1<<20)

	var pdfBytes []byte
	var dataURI bool

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(maxPDFBytes); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid upload or file exceeds 100 MB limit")
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Missing PDF file field")
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, maxPDFBytes+1))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Failed to read uploaded file")
			return
		}
		if len(data) > maxPDFBytes {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "PDF exceeds 100 MB limit")
			return
		}
		pdfBytes = data
		dataURI = r.FormValue("dataUri") == "true"
	} else {
		data, err := io.ReadAll(io.LimitReader(r.Body, maxPDFBytes+1))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Failed to read request body")
			return
		}
		if len(data) > maxPDFBytes {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "PDF exceeds 100 MB limit")
			return
		}
		pdfBytes = data
		dataURI = r.URL.Query().Get("dataUri") == "true"
	}

	encoded, err := encodePDFToBase64(pdfBytes, dataURI)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"base64":       encoded,
		"pdfBytes":     len(pdfBytes),
		"base64Length": len(encoded),
	})
}

func handleDecode(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBase64Bytes)

	var req struct {
		Base64   string `json:"base64"`
		Filename string `json:"filename"`
	}

	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
	} else {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Failed to read Base64 input")
			return
		}
		req.Base64 = string(raw)
		req.Filename = r.URL.Query().Get("filename")
	}

	pdfBytes, err := decodeBase64PDF(req.Base64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	name := sanitizeFilename(req.Filename)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, name))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))
	_, _ = w.Write(pdfBytes)
}

func writeJSONError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func encodePDFToBase64(pdfBytes []byte, dataURI bool) (string, error) {
	if len(pdfBytes) == 0 {
		return "", errors.New("input PDF is empty")
	}
	if !hasPDFHeader(pdfBytes) {
		return "", errors.New("input file does not appear to be a valid PDF (missing %PDF- header)")
	}
	encoded := base64.StdEncoding.EncodeToString(pdfBytes)
	if dataURI {
		return "data:application/pdf;base64," + encoded, nil
	}
	return encoded, nil
}

func decodeBase64PDF(raw string) ([]byte, error) {
	cleaned := cleanBase64Input(raw)
	if cleaned == "" {
		return nil, errors.New("Base64 input is empty")
	}

	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}

	var decoded []byte
	var decodeErr error
	for _, enc := range encodings {
		b, err := enc.DecodeString(cleaned)
		if err == nil {
			decoded = b
			decodeErr = nil
			break
		}
		decodeErr = err
	}
	if decodeErr != nil {
		return nil, fmt.Errorf("invalid Base64 input: %w", decodeErr)
	}
	if !hasPDFHeader(decoded) {
		return nil, errors.New("decoded data does not appear to be a valid PDF (missing %PDF- header)")
	}
	return decoded, nil
}

func cleanBase64Input(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) > 5 && strings.EqualFold(s[:5], "data:") {
		if idx := strings.Index(strings.ToLower(s), ";base64,"); idx != -1 {
			s = s[idx+len(";base64,"):]
		}
	}
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, s)
}

func hasPDFHeader(data []byte) bool {
	limit := len(data)
	if limit > 1024 {
		limit = 1024
	}
	return bytes.Contains(data[:limit], []byte("%PDF-"))
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(filepath.Base(name))
	if name == "" || name == "." || name == "/" {
		return "converted.pdf"
	}
	name = strings.Map(func(r rune) rune {
		switch r {
		case '"', '\\', '/', ':', '*', '?', '<', '>', '|':
			return '_'
		default:
			return r
		}
	}, name)
	if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
		name += ".pdf"
	}
	return name
}

func launchBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}
