function setupBookmarks() {
	const panel = document.querySelector('#bookmarks');
	if (!panel) return;

	const { package: packageName, document: documentName, catalog } = document.body.dataset;
	const inCatalog = catalog !== undefined;
	const list = document.querySelector('#bookmark-list');
	const empty = document.querySelector('#bookmarks-empty');
	const status = document.querySelector('#bookmark-status');
	const toc = document.querySelector('#toc');
	const prefix = 'docv.bookmark:';
	const headings = new Map();
	let bookmarks = new Map();

	function storageUnavailable() {
		status.textContent = 'No se pudo acceder al almacenamiento. Los cambios solo se conservan en esta página.';
	}
	function readBookmarks() {
		try {
			const entries = new Map();
			for (let i = 0; i < localStorage.length; i++) {
				const key = localStorage.key(i);
				if (!key?.startsWith(prefix)) continue;
				let identity;
				try { identity = JSON.parse(key.slice(prefix.length)); }
				catch { continue; }
				if (!Array.isArray(identity) || identity.length !== 3 ||
					!identity.every(value => typeof value === 'string' && value && value.isWellFormed?.() !== false)) continue;
				const [pkg, doc, id] = identity;
				if (inCatalog ? pkg.includes('/') || pkg === '.' || pkg === '..' : pkg !== packageName) continue;
				if (doc.split('/').some(part => !part || part === '.' || part === '..')) continue;
				const title = localStorage.getItem(key);
				if (title) entries.set(key, { pkg, doc, id, title });
			}
			bookmarks = entries;
		} catch { storageUnavailable(); }
	}
	function bookmarkURL({ pkg, doc, id }, missing) {
		const root = inCatalog ? `/docs/${encodeURIComponent(pkg)}/` : '/';
		const path = doc.split('/').map(encodeURIComponent).join('/');
		return root + path + (missing ? '' : '#' + encodeURIComponent(id));
	}
	function update(key, bookmark) {
		if (bookmark) bookmarks.set(key, bookmark);
		else bookmarks.delete(key);
		try {
			if (bookmark) localStorage.setItem(key, bookmark.title);
			else localStorage.removeItem(key);
			status.textContent = '';
		} catch {
			storageUnavailable();
			panel.open = true;
		}
		render();
	}
	function render() {
		list.replaceChildren();
		for (const [key, bookmark] of [...bookmarks].sort(([a], [b]) => a.localeCompare(b))) {
			const missing = bookmark.pkg === packageName && bookmark.doc === documentName && !headings.has(key);
			const entry = document.createElement('li');
			const link = document.createElement('a');
			const title = document.createElement('span');
			const description = document.createElement('small');
			const remove = document.createElement('button');
			link.href = bookmarkURL(bookmark, missing);
			title.textContent = bookmark.title;
			description.textContent = `${bookmark.pkg} / ${bookmark.doc}${missing ? ' · sección no disponible' : ''}`;
			remove.textContent = '×';
			remove.setAttribute('aria-label', `Quitar marcador: ${bookmark.title} (${bookmark.doc})`);
			remove.onclick = () => {
				update(key, null);
				(panel.hidden ? document.querySelector('#theme') : panel.querySelector('summary')).focus();
			};
			link.append(title, description);
			entry.append(link, remove);
			list.append(entry);
		}
		for (const [key, button] of headings) {
			button.textContent = bookmarks.has(key) ? '★' : '☆';
			button.setAttribute('aria-pressed', bookmarks.has(key));
		}
		empty.hidden = bookmarks.size !== 0;
		panel.hidden = !headings.size && !bookmarks.size;
	}

	const titles = new Map();
	for (const heading of document.querySelectorAll('article :is(h1,h2,h3,h4,h5,h6)[id]')) {
		const title = heading.textContent.trim();
		if (!title) continue;
		const id = heading.querySelector('[data-section-anchor]')?.id ?? heading.id;
		const occurrence = (titles.get(title) ?? 0) + 1;
		titles.set(title, occurrence);
		const bookmark = { pkg: packageName, doc: documentName, id, title: occurrence > 1 ? `${title} (${occurrence})` : title };
		const key = prefix + JSON.stringify([packageName, documentName, id]);
		const row = document.createElement('div');
		const link = document.createElement('a');
		const button = document.createElement('button');
		link.href = '#' + encodeURIComponent(id);
		link.textContent = title;
		if (heading.tagName !== 'H1' && heading.tagName !== 'H2') row.className = 'sub';
		button.setAttribute('aria-label', `Marcador: ${bookmark.title}`);
		button.onclick = () => update(key, bookmarks.has(key) ? null : bookmark);
		headings.set(key, button);
		row.append(link, button);
		toc.append(row);
	}
	if (toc) toc.parentElement.hidden = !headings.size;

	readBookmarks();
	render();
	try {
		const id = decodeURIComponent(location.hash.slice(1));
		const key = prefix + JSON.stringify([packageName, documentName, id]);
		if (bookmarks.has(key) && !headings.has(key)) panel.open = true;
	} catch { /* Un fragmento mal formado no es un marcador. */ }
	window.addEventListener('storage', ({ key }) => {
		if (key !== null && !key.startsWith(prefix)) return;
		readBookmarks();
		render();
	});
}

setupBookmarks();
