// Small SVG vocabulary shared by every scene. All scenes are 900 units tall.
export const C = {
	paper: '#E9D9BA', ivory: '#F4EBD9', ink: '#29251F', olive: '#77734F', deepOlive: '#4A4832',
	burgundy: '#864C45', wine: '#5B2F2C', mustard: '#B28A43', straw: '#D3B273', slate: '#56605E',
	fog: '#B9B49C', brick: '#A8523F', night: '#22282B', sand: '#D9B98A', teal: '#4F6A66'
};

export function rng(seed) {
	let a = seed;
	return () => {
		a = (a + 0x6d2b79f5) | 0;
		let t = Math.imul(a ^ (a >>> 15), 1 | a);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}
export const range = (n, f) => Array.from({ length: n }, (_, i) => f(i)).join('');
export const rect = (x, y, w, h, f, o = '') => `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${f}" ${o}/>`;
export const circ = (x, y, r, f, o = '') => `<circle cx="${x}" cy="${y}" r="${r}" fill="${f}" ${o}/>`;
export const oval = (x, y, a, b, f, o = '') => `<ellipse cx="${x}" cy="${y}" rx="${a}" ry="${b}" fill="${f}" ${o}/>`;
export const path = (d, f, o = '') => `<path d="${d}" fill="${f}" ${o}/>`;
export const poly = (p, f, o = '') => `<polygon points="${p.map((q) => q.join(',')).join(' ')}" fill="${f}" ${o}/>`;
export const line = (x1, y1, x2, y2, s, w = 2, o = '') =>
	`<line x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}" stroke="${s}" stroke-width="${w}" ${o}/>`;
export const at = (x, y, s, inner, r = 0) => `<g transform="translate(${x} ${y}) rotate(${r}) scale(${s})">${inner}</g>`;
export const pt = (cx, cy, r, a) => [cx + r * Math.cos(a), cy + r * Math.sin(a)];

export function rays(cx, cy, n, r, f, o = '', from = 0, span = Math.PI * 2) {
	const st = span / (n * 2);
	return range(n, (i) => {
		const a = from + i * 2 * st;
		return poly([[cx, cy], pt(cx, cy, r, a), pt(cx, cy, r, a + st)], f, o);
	});
}
export function hills(W, y, amp, f, seed, H = 900) {
	const r = rng(seed);
	let d = `M0 ${y}`;
	const step = 200;
	for (let x = 0; x < W; x += step)
		d += ` C${x + 70} ${y - r() * amp} ${x + 130} ${y - r() * amp} ${x + step} ${y - r() * amp * 0.5}`;
	return path(`${d} L${W + step} ${H} L0 ${H}Z`, f);
}
export function gear(cx, cy, r, teeth, f, hole, holeFill, rot = 0) {
	const p = [];
	const s = (Math.PI * 2) / teeth;
	for (let i = 0; i < teeth; i++) {
		const a = i * s + rot;
		p.push(pt(cx, cy, r, a), pt(cx, cy, r, a + s * 0.45), pt(cx, cy, r * 0.86, a + s * 0.55), pt(cx, cy, r * 0.86, a + s * 0.95));
	}
	return poly(p, f) + circ(cx, cy, r * 0.68, 'none', `stroke="${holeFill}" stroke-width="${r * 0.03}"`) +
		range(6, (i) => circ(...pt(cx, cy, r * 0.46, (i * Math.PI) / 3 + rot), r * 0.12, holeFill)) + circ(cx, cy, hole, holeFill);
}
// Figures stand on y=0 and are about 100 units tall.
export const man = (f, hat = true) =>
	path('M-13 -76 C-19 -70 -20 -45 -21 -26 L-13 -24 L-11 0 L-2 0 L0 -24 L3 0 L12 0 L13 -24 L21 -26 C20 -45 19 -70 13 -76 L5 -80 L-5 -80Z', f) +
	oval(0, -87, 7, 9, f) + (hat ? path('M-14 -91 Q0 -87 14 -91 L9 -94 Q8 -103 3 -102 Q0 -100 -3 -102 Q-8 -103 -9 -94Z', f) : '');
export const lady = (f) =>
	path('M-7 -78 L7 -78 C11 -70 8 -62 6 -56 C12 -44 20 -32 24 -24 L-24 -24 C-20 -32 -12 -44 -6 -56 C-8 -62 -11 -70 -7 -78Z', f) +
	path('M-8 -24 L-4 -24 L-3 0 L-8 0Z M4 -24 L8 -24 L8 0 L3 0Z', f) + oval(0, -87, 6.5, 8.5, f) +
	path('M-8 -86 C-12 -100 12 -100 8 -86 C12 -80 9 -76 5 -78 L-5 -78 C-9 -76 -12 -80 -8 -86Z', f);
export const palm = (f) =>
	path('M-6 0 C-2 -80 2 -160 14 -230 L22 -230 C14 -160 10 -80 10 0Z', f) +
	[-165, -140, -105, -70, -35, -8, 18, 196].map((a) => `<g transform="translate(18 -230) rotate(${a})">${path('M0 0 C30 -26 80 -22 112 12 C78 0 36 4 0 8Z', f)}</g>`).join('');
export function rain(W, n, seed, stroke, o = 0.4, slant = 26) {
	const r = rng(seed);
	return `<g opacity="${o}">${range(n, () => { const x = r() * (W + 100), y = r() * 900, l = 50 + r() * 90; return line(x, y, x - slant * (l / 100), y + l, stroke, 2); })}</g>`;
}
