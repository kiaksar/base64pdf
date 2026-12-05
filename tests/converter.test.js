'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const {
  DATA_URI_PREFIX,
  hasPDFHeader,
  cleanBase64Input,
  encodePDFBuffer,
  decodeBase64ToPDFBuffer,
} = require('../lib/converter');

const SAMPLE_PDF = Buffer.from('%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n%%EOF\n', 'utf8');

test('round-trip encodePDFBuffer -> decodeBase64ToPDFBuffer', () => {
  const b64 = encodePDFBuffer(SAMPLE_PDF, false);
  const decoded = decodeBase64ToPDFBuffer(b64);
  assert.deepEqual(decoded, SAMPLE_PDF);
});

test('encodePDFBuffer with dataUri flag', () => {
  const b64 = encodePDFBuffer(SAMPLE_PDF, true);
  assert.ok(b64.startsWith(DATA_URI_PREFIX));
  const decoded = decodeBase64ToPDFBuffer(b64);
  assert.deepEqual(decoded, SAMPLE_PDF);
});

test('decodeBase64ToPDFBuffer strips whitespace, newlines, and URL-safe chars', () => {
  const b64 = encodePDFBuffer(SAMPLE_PDF, true);
  const noisy = `  ${b64.slice(0, 34)}\n\r\t ${b64.slice(34)}  `;
  const decoded = decodeBase64ToPDFBuffer(noisy);
  assert.deepEqual(decoded, SAMPLE_PDF);
});

test('decodeBase64ToPDFBuffer rejects invalid inputs', () => {
  assert.throws(() => decodeBase64ToPDFBuffer('   '), /empty/i);
  assert.throws(() => decodeBase64ToPDFBuffer('%%%not-base64%%%'), /invalid base64/i);
  assert.throws(() => decodeBase64ToPDFBuffer('SGVsbG8gd29ybGQ='), /missing %PDF-/i);
});

test('encodePDFBuffer rejects empty or non-PDF buffer', () => {
  assert.throws(() => encodePDFBuffer(Buffer.alloc(0)), /empty/i);
  assert.throws(() => encodePDFBuffer(Buffer.from('Hello world')), /missing %PDF-/i);
});

test('hasPDFHeader detects %PDF- within first 1024 bytes', () => {
  assert.equal(hasPDFHeader(SAMPLE_PDF), true);
  assert.equal(hasPDFHeader(Buffer.from('   %PDF-1.7')), true);
  assert.equal(hasPDFHeader(Buffer.from('not a pdf')), false);
});

test('cleanBase64Input normalizes padding', () => {
  assert.equal(cleanBase64Input('SGVsbG8'), 'SGVsbG8=');
});
