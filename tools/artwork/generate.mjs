// Renders every scene to WebP through a local Chrome. Usage: npm run generate [id-filter]
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';
import puppeteer from 'puppeteer-core';
import { films } from './scenes.mjs';

const require = createRequire(import.meta.url);
const OUT = new URL('../../backend/internal/assets/', import.meta.url).pathname;
const CHROME = process.env.CHROME_PATH ??
	['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', '/usr/bin/google-chrome', '/usr/bin/chromium'].find(existsSync);

const font = (pkg, family, w) => {
	const file = join(dirname(require.resolve(`@fontsource/${pkg}/package.json`)), `files/${pkg}-latin-${w}-normal.woff2`);
	return `@font-face{font-family:"${family}";font-weight:100 900;src:url(data:font/woff2;base64,${readFileSync(file).toString('base64')})}`;
};
const css = [
	font('limelight', 'Limelight', 400), font('oswald', 'Oswald', 700), font('abril-fatface', 'Abril Fatface', 400),
	font('playfair-display', 'Playfair Display', 900), font('josefin-sans', 'Josefin Sans', 700), font('rozha-one', 'Rozha One', 400),
	font('dm-serif-display', 'DM Serif Display', 400)
].join('') + '*{margin:0}body{background:#E9D9BA}svg{display:block}';

// Print finish: halftone dots, paper tooth and slightly faded edges.
const finish = (W) => `<defs>
	<filter id="g" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".8" numOctaves="3" seed="4"/><feColorMatrix values="0 0 0 0 .16 0 0 0 0 .14 0 0 0 0 .1 0 0 0 1.5 -.72"/></filter>
	<filter id="b" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".012 .02" numOctaves="4" seed="9"/><feColorMatrix values="0 0 0 0 .96 0 0 0 0 .9 0 0 0 0 .76 0 0 0 1.6 -.75"/></filter>
	<pattern id="h" width="5" height="5" patternUnits="userSpaceOnUse" patternTransform="rotate(32)"><circle cx="2" cy="2" r="1" fill="#29251F" opacity=".16"/></pattern></defs>
	<rect width="${W}" height="900" fill="url(#h)"/><rect width="${W}" height="900" filter="url(#b)" opacity=".1"/><rect width="${W}" height="900" filter="url(#g)" opacity=".4"/>`;

function poster(f) {
	const M = 26, inner = 600 - M * 2, top = f.pos === 'top', twoLine = f.title.length > 1;
	const text = f.title.map((t, i) => `<text class="fit" data-w="${inner - 56}" data-max="${twoLine ? 118 : 190}" x="300" text-anchor="middle" font-family="${f.font}" font-weight="700" fill="${f.ink}">${t}</text>`).join('');
	return `<svg xmlns="http://www.w3.org/2000/svg" width="600" height="900" viewBox="0 0 600 900" data-pos="${f.pos}">
		<rect width="600" height="900" fill="#EFE3C8"/><clipPath id="c"><rect x="${M}" y="${M}" width="${inner}" height="${900 - M * 2}"/></clipPath>
		<g clip-path="url(#c)"><g id="art">${f.scene({ W: 600, cx: 300, L: false })}</g>${f.panel ? `<rect id="panel" x="0" width="600" height="900" fill="${f.panel}"/>` : ''}
		<g id="title">${text}<text id="by" x="300" text-anchor="middle" font-family="Josefin Sans" font-size="22" fill="${f.ink}">${f.by}</text></g></g>${finish(600)}</svg>`;
}
// Runs in the page: fits each title line to the measure, then sets the block at the top or bottom.
function layout() {
	const svg = document.querySelector('svg'), top = svg.dataset.pos === 'top';
	const lines = [...document.querySelectorAll('.fit')];
	let y = 0;
	for (const t of lines) {
		t.setAttribute('font-size', 100);
		const size = Math.min(+t.dataset.max, (100 * +t.dataset.w) / t.getComputedTextLength());
		t.setAttribute('font-size', size);
		const box = document.createElement('canvas').getContext('2d');
		box.font = `700 ${size}px "${t.getAttribute('font-family')}"`;
		const m = box.measureText(t.textContent);
		y += m.actualBoundingBoxAscent + (y ? 20 : 0);
		t.setAttribute('y', y);
		y += Math.max(0, m.actualBoundingBoxDescent);
	}
	const by = document.querySelector('#by');
	by.setAttribute('y', y + 40);
	const h = y + 40, offset = top ? 62 : 900 - 58 - h;
	document.querySelector('#title').setAttribute('transform', `translate(0 ${offset})`);
	const panel = document.querySelector('#panel');
	if (panel) {
		panel.setAttribute('y', offset - 34);
		// Lift the artwork so the panel does not hide its focal point.
		document.querySelector('#art').setAttribute('transform', `translate(0 ${-Math.max(0, (900 - offset + 34 - 180) * 0.3)})`);
	} else if (top) document.querySelector('#art').setAttribute('transform', `translate(0 ${Math.max(0, (offset + h - 190) * 0.12)})`);
}

const only = process.argv[2];
const browser = await puppeteer.launch({ executablePath: CHROME, headless: true });
const page = await browser.newPage();
for (const f of films.filter((f) => !only || f.id.includes(only))) {
	for (const [dir, W, svg] of [
		['posters', 600, poster(f)],
		['backdrops', 1600, `<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="900" viewBox="0 0 1600 900">${f.scene({ W: 1600, cx: 860, L: true })}${finish(1600)}</svg>`]
	]) {
		await page.setViewport({ width: W, height: 900 });
		await page.setContent(`<style>${css}</style>${svg}`);
		await page.evaluate(() => Promise.all([...document.fonts].map((x) => x.load())));
		if (dir === 'posters') await page.evaluate(layout);
		writeFileSync(join(OUT, dir, `${f.id}.webp`), await page.screenshot({ type: 'webp', quality: 74 }));
	}
}
await browser.close();
