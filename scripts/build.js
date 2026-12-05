'use strict';

const { packager } = require('@electron/packager');
const path = require('path');
const fs = require('fs');

async function build() {
  const rootDir = path.resolve(__dirname, '..');
  const outDir = path.join(rootDir, 'dist');

  fs.mkdirSync(outDir, { recursive: true });

  const commonOptions = {
    dir: rootDir,
    name: 'Base64PDF',
    out: outDir,
    overwrite: true,
    asar: true,
    prune: true,
    ignore: [
      /^\/\.git($|\/)/,
      /^\/dist($|\/)/,
      /^\/tests($|\/)/,
      /^\/scripts($|\/)/,
      /^\/web($|\/)/,
      /^\/go\.mod$/,
      /^\/main_test\.go$/,
      /^\/build\.sh$/,
      /^\/\.gitignore$/,
    ],
  };

  console.log('Packaging macOS (Intel x64)...');
  const macX64 = await packager({
    ...commonOptions,
    platform: 'darwin',
    arch: 'x64',
    icon: path.join(rootDir, 'assets', 'icon.icns'),
  });
  console.log(' ->', macX64);

  console.log('Packaging macOS (Apple Silicon arm64)...');
  const macArm64 = await packager({
    ...commonOptions,
    platform: 'darwin',
    arch: 'arm64',
    icon: path.join(rootDir, 'assets', 'icon.icns'),
  });
  console.log(' ->', macArm64);

  console.log('Packaging Windows (Intel x64)...');
  const winX64 = await packager({
    ...commonOptions,
    platform: 'win32',
    arch: 'x64',
    icon: path.join(rootDir, 'assets', 'icon.ico'),
  });
  console.log(' ->', winX64);

  console.log('\nBuild complete! Distributables are in dist/');
}

build().catch((err) => {
  console.error('Build failed:', err);
  process.exit(1);
});
