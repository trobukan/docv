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
