const theme = document.querySelector('#theme');
function setTheme(light) {
	document.documentElement.classList.toggle('light', light);
	theme.textContent = light ? '☾' : '☼';
}
function preferences() {
	try { return JSON.parse(localStorage.getItem('docv')) || {}; }
	catch { return {}; }
}
setTheme(Boolean(preferences().light));
theme.onclick = () => {
	const light = !document.documentElement.classList.contains('light');
	setTheme(light);
	try { localStorage.setItem('docv', JSON.stringify({ ...preferences(), light })); }
	catch { /* El tema permanece activo en esta página. */ }
};

// Algunos paquetes no instalan las imágenes del README.
for (const image of document.querySelectorAll('article img')) {
	if (image.src.startsWith(location.origin + '/')) {
		const fallback = () => image.replaceWith(image.alt);
		image.addEventListener('error', fallback, { once: true });
		if (image.complete && !image.naturalWidth) fallback();
	}
}

const toc = document.querySelector('#toc');
for (const heading of document.querySelectorAll('article :is(h1,h2,h3)[id]')) {
	const text = heading.textContent.trim();
	if (!text) continue;
	const link = document.createElement('a');
	link.href = '#' + heading.id;
	link.textContent = text;
	if (heading.tagName === 'H3') link.className = 'sub';
	toc.append(link);
}
if (toc) toc.parentElement.hidden = toc.childElementCount < 2;

for (const block of document.querySelectorAll('article pre')) {
	const copy = document.createElement('button');
	copy.className = 'copy';
	copy.textContent = 'copiar';
	copy.onclick = async () => {
		try {
			await navigator.clipboard.writeText(block.textContent);
			copy.textContent = 'copiado';
		} catch {
			copy.textContent = 'no se pudo copiar';
		}
		setTimeout(() => { copy.textContent = 'copiar'; }, 1800);
	};
	block.before(copy);
}

function restoreReadingPosition() {
	const { package: packageName, document: documentName } = document.body.dataset;
	if (documentName === undefined) return;

	const key = 'docv.position:' + JSON.stringify([packageName, documentName]);
	let saved = 0;
	try {
		const value = Number(localStorage.getItem(key));
		if (Number.isFinite(value) && value > 0) saved = value;
	} catch { /* El lector sigue disponible sin almacenamiento. */ }

	let position = saved;
	let timer;
	function save() {
		clearTimeout(timer);
		timer = undefined;
		try { localStorage.setItem(key, String(position)); }
		catch { /* El lector sigue disponible sin almacenamiento. */ }
	}
	function remember(y) {
		if (!Number.isFinite(y) || y < 0 || y === position) return;
		position = y;
		timer ??= setTimeout(save, 200);
	}
	window.addEventListener('pagehide', () => {
		if (timer !== undefined) save();
	});

	const frame = document.querySelector('main > iframe[data-src]');
	if (frame) {
		window.addEventListener('message', ({ source, origin, data }) => {
			if (source === frame.contentWindow && origin === 'null' && data?.type === 'docv:position') {
				remember(data.y);
			}
		});
		const url = new URL(frame.dataset.src, location.href);
		url.searchParams.set('docv-position', String(saved));
		function openSection() {
			url.hash = location.hash;
			if (frame.src !== url.href) frame.src = url.href;
		}
		openSection();
		window.addEventListener('hashchange', openSection);
		return;
	}

	window.addEventListener('scroll', () => remember(scrollY), { passive: true });
	window.addEventListener('load', async () => {
		await document.fonts.ready;
		if (!location.hash && scrollY === 0 && saved > 0) {
			scrollTo({ top: saved, behavior: 'instant' });
		}
	}, { once: true });
}

restoreReadingPosition();
