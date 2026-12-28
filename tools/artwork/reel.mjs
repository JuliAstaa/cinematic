// Builds the demo reel: a film leader countdown followed by a slow pan over the backdrops.
// It stands in for every title until real media files exist. Needs ffmpeg and Chrome.
import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import puppeteer from 'puppeteer-core';
import { films } from './scenes.mjs';

const ASSETS = new URL('../../backend/internal/assets/', import.meta.url).pathname;
const CHROME = process.env.CHROME_PATH ??
	['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', '/usr/bin/google-chrome', '/usr/bin/chromium'].find(existsSync);
const FPS = 24, SHOT = 6, FADE = 1, W = 960, H = 540;
const tmp = mkdtempSync(join(tmpdir(), 'reel-'));
const ff = (...a) => execFileSync('ffmpeg', ['-hide_banner', '-loglevel', 'error', '-y', ...a], { stdio: 'inherit' });

const browser = await puppeteer.launch({ executablePath: CHROME, headless: true });
const page = await browser.newPage();
await page.setViewport({ width: W, height: H });
for (let i = 0; i < 5 * FPS; i++) {
	const n = 5 - Math.floor(i / FPS), a = ((i % FPS) / FPS) * Math.PI * 2 - Math.PI / 2, R = 700, big = a > Math.PI / 2 ? 1 : 0;
	const j = Math.sin(i * 12.9) * 1.6, x = W / 2, y = H / 2;
	await page.setContent(`<body style="margin:0"><svg width="${W}" height="${H}" style="display:block;background:#D8C8A2"><path d="M${x} ${y} L${x} ${y - R} A${R} ${R} 0 ${big} 1 ${x + R * Math.cos(a)} ${y + R * Math.sin(a)}Z" fill="#B9A87F"/><g stroke="#29251F" fill="none" stroke-width="3" transform="translate(${j} ${j / 2})"><path d="M0 ${y}H${W}M${x} 0V${H}"/><circle cx="${x}" cy="${y}" r="205"/><circle cx="${x}" cy="${y}" r="185"/></g><text x="${x + j}" y="${y + 88}" text-anchor="middle" font-family="Georgia" font-weight="700" font-size="250" fill="#29251F">${n}</text><path d="M${(i * 137) % W} 0V${H}" stroke="#F4EBD9" opacity=".5"/></svg>`);
	writeFileSync(join(tmp, `l${String(i).padStart(4, '0')}.png`), await page.screenshot());
}
await browser.close();

const shots = films.slice(0, 18).map((f) => join(ASSETS, 'backdrops', `${f.id}.webp`));
const inputs = ['-framerate', String(FPS), '-i', join(tmp, 'l%04d.png'), ...shots.flatMap((s) => ['-i', s])];
const n = SHOT * FPS;
let graph = `[0:v]settb=1/${FPS},format=yuv420p[v0];`;
shots.forEach((_, i) => {
	const zoom = i % 2 ? `1.14-0.12*on/${n}` : `1.02+0.12*on/${n}`;
	graph += `[${i + 1}:v]scale=2880:-1,zoompan=z='${zoom}':x='(iw-iw/zoom)*${i % 3 ? 0.7 : 0.4}':y='(ih-ih/zoom)/2':d=${n}:s=${W}x${H}:fps=${FPS},settb=1/${FPS},format=yuv420p[s${i}];`;
});
let t = 5, last = 'v0';
shots.forEach((_, i) => { graph += `[${last}][s${i}]xfade=transition=fade:duration=${FADE}:offset=${t - FADE}[v${i + 1}];`; last = `v${i + 1}`; t += SHOT - FADE; });
// A leader pip each second, then a quiet drone, so the volume control is audible.
const audio = `0.10*sin(2*PI*880*t)*lt(mod(t,1),0.07)*lt(t,5)+gte(t,5)*0.05*(1+0.4*sin(2*PI*0.2*t))*(sin(2*PI*110*t)+0.6*sin(2*PI*164.8*t)+0.4*sin(2*PI*220*t))`;
ff(...inputs, '-f', 'lavfi', '-i', `aevalsrc='${audio}':s=44100:d=${t}`, '-filter_complex', graph.slice(0, -1), '-map', `[${last}]`, '-map', `${shots.length + 1}:a`,
	'-c:v', 'libx264', '-preset', 'slow', '-crf', '27', '-pix_fmt', 'yuv420p', '-g', '48', '-c:a', 'aac', '-b:a', '64k', '-t', String(t), '-movflags', '+faststart', join(ASSETS, 'reel', 'demo-reel.mp4'));
rmSync(tmp, { recursive: true });
