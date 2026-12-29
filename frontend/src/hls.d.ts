// The smaller build ships without its own types.
declare module 'hls.js/light' {
	export * from 'hls.js';
	export { default } from 'hls.js';
}
