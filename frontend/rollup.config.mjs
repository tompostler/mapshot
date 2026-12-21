import typescript from '@rollup/plugin-typescript';
import { nodeResolve } from '@rollup/plugin-node-resolve';
import { rollupPluginHTML as html } from '@web/rollup-plugin-html';
import copy from 'rollup-plugin-copy'
import postcss from 'rollup-plugin-postcss'
import url from '@rollup/plugin-url';
import terser from '@rollup/plugin-terser';

// Plugins keep per-build state, so each build gets its own instances.
// extractAssets is off so thumbnail.png and manifest.json keep the fixed names that embed/regen.go loads; rollup-plugin-copy puts them in place.
function plugins(input) {
    return [
        postcss({
            minimize: true,
            plugins: []
        }),
        url({
            limit: 2048,
            include: ['**/*.svg', '**/*.png', '**/*.jpg', '**/*.gif'],
            fileName: '[name]-[hash][extname]',
        }),
        html({ input: { path: input, name: 'index.html' }, extractAssets: false, minify: true }),
        typescript(),
        nodeResolve(),
        terser(),
    ];
}

export default [{
    external: ['leaflet'],
    output: {
        dir: 'dist/viewer',
        format: 'iife',
        // Use the Leaflet global as-is rather than a frozen namespace copy, as rollup 2 did.
        interop: 'esModule',
        sourcemap: true,
        entryFileNames: '[name]-[hash].js',
        globals: {
            leaflet: 'L',
        },
    },
    plugins: [
        copy({
            targets: [{ src: '../thumbnail.png', dest: 'dist/viewer' }]
        }),
        copy({
            targets: [{ src: "manifest.json", dest: "dist/viewer" }],
        }),
    ].concat(plugins('viewer.html')),
}, {
    external: ['leaflet'],
    output: {
        dir: 'dist/listing',
        format: 'iife',
        sourcemap: true,
        entryFileNames: '[name]-[hash].js',
    },
    plugins: [
        copy({
            targets: [{ src: '../thumbnail.png', dest: 'dist/listing' }]
        }),
    ].concat(plugins('listing.html')),
}];
