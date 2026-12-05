'use strict';

const PDF_MAGIC = Buffer.from('%PDF-', 'ascii');
const DATA_URI_PREFIX = 'data:application/pdf;base64,';

/**
 * Checks whether a buffer contains the %PDF- header within the first 1024 bytes.
 * @param {Buffer} buf
 * @returns {boolean}
 */
function hasPDFHeader(buf) {
  if (!Buffer.isBuffer(buf) || buf.length < PDF_MAGIC.length) {
    return false;
  }
  const head = buf.subarray(0, Math.min(buf.length, 1024));
  return head.includes(PDF_MAGIC);
}

/**
 * Strips optional data: URI prefix and all whitespace from a Base64 string,
 * and normalizes URL-safe Base64 characters (-, _) and missing padding (=).
 * @param {string} raw
 * @returns {string}
 */
function cleanBase64Input(raw) {
  if (typeof raw !== 'string') {
    return '';
  }
  let s = raw.trim();
  if (s.toLowerCase().startsWith('data:')) {
    const idx = s.toLowerCase().indexOf(';base64,');
    if (idx !== -1) {
      s = s.slice(idx + ';base64,'.length);
    }
  }
  s = s.replace(/\s+/g, '');
  // Normalize URL-safe base64 to standard base64
  s = s.replace(/-/g, '+').replace(/_/g, '/');
  // Pad to multiple of 4 if needed
  const mod = s.length % 4;
  if (mod === 2) s += '==';
  else if (mod === 3) s += '=';
  return s;
}

/**
 * Validates that a cleaned string is strictly valid Base64 syntax.
 * @param {string} cleaned
 * @returns {boolean}
 */
function isValidBase64Syntax(cleaned) {
  if (!cleaned || cleaned.length % 4 !== 0) {
    return false;
  }
  return /^[A-Za-z0-9+/]*={0,2}$/.test(cleaned);
}

/**
 * Encodes a PDF Buffer to a Base64 string (optionally with data: URI prefix).
 * @param {Buffer} pdfBuffer
 * @param {boolean} [dataUri=false]
 * @returns {string}
 */
function encodePDFBuffer(pdfBuffer, dataUri = false) {
  if (!Buffer.isBuffer(pdfBuffer) || pdfBuffer.length === 0) {
    throw new Error('Input PDF is empty.');
  }
  if (!hasPDFHeader(pdfBuffer)) {
    throw new Error('Input file does not appear to be a valid PDF (missing %PDF- header).');
  }
  const b64 = pdfBuffer.toString('base64');
  return dataUri ? DATA_URI_PREFIX + b64 : b64;
}

/**
 * Decodes a Base64 string (raw or data URI) into a validated PDF Buffer.
 * @param {string} rawBase64
 * @returns {Buffer}
 */
function decodeBase64ToPDFBuffer(rawBase64) {
  const cleaned = cleanBase64Input(rawBase64);
  if (!cleaned) {
    throw new Error('Base64 input is empty.');
  }
  if (!isValidBase64Syntax(cleaned)) {
    throw new Error('Invalid Base64 input: contains unexpected characters or invalid length.');
  }
  const decoded = Buffer.from(cleaned, 'base64');
  if (!hasPDFHeader(decoded)) {
    throw new Error('Decoded data does not appear to be a valid PDF (missing %PDF- header).');
  }
  return decoded;
}

module.exports = {
  DATA_URI_PREFIX,
  hasPDFHeader,
  cleanBase64Input,
  encodePDFBuffer,
  decodeBase64ToPDFBuffer,
};
