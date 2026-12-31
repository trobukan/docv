const search = document.querySelector('input');
const tabs = document.querySelectorAll('[data-view]');
const theme = document.querySelector('#theme');
const list = document.querySelector('ul');
const rows = [...list.children].map(row => ({
	row, name: row.querySelector('span').textContent,
	link: row.querySelector('a'), star: row.querySelector('button')
}));

let settings = { favorites: [], recent: [], light: false };
try {
	Object.assign(settings, JSON.parse(localStorage.getItem('docv')));
} catch { /* El navegador puede bloquear el almacenamiento local. */ }

function save() {
	try { localStorage.setItem('docv', JSON.stringify(settings)); }
	catch { /* Mantener las preferencias en memoria. */ }
}

function applyTheme() {
	document.documentElement.classList.toggle('light', settings.light);
	theme.textContent = settings.light ? '☾' : '☼';
}

theme.onclick = () => {
	settings.light = !settings.light;
	applyTheme();
	save();
};

let view = 'all';
function filter() {
	const query = search.value.trim().toLowerCase();
	let count = 0;
	for (const { row, name, star } of rows) {
		const favorite = settings.favorites.includes(name);
		star.setAttribute('aria-pressed', favorite);
		star.textContent = favorite ? '★' : '☆';
		row.hidden = !name.toLowerCase().includes(query) ||
			(view !== 'all' && !settings[view].includes(name));
		if (!row.hidden) count++;
	}
	document.querySelector('#count').textContent = count === 1 ? '1 paquete' : `${count} paquetes`;
	document.querySelector('#empty').hidden = count !== 0;
}

function showResults() {
	filter();
	document.querySelector('[aria-live]').scrollIntoView({ block: 'nearest' });
}

for (const tab of tabs) {
	tab.onclick = () => {
		view = tab.dataset.view;
		for (const item of tabs) item.setAttribute('aria-pressed', item === tab);
		const ordered = view === 'recent'
			? [...rows].sort((a, b) => settings.recent.indexOf(a.name) - settings.recent.indexOf(b.name))
			: rows;
		list.replaceChildren(...ordered.map(item => item.row));
		showResults();
	};
}

for (const { name, link, star } of rows) {
	star.onclick = () => {
		const favorites = settings.favorites;
		settings.favorites = favorites.includes(name)
			? favorites.filter(item => item !== name) : [...favorites, name];
		save();
		filter();
	};
	link.onclick = () => {
		try {
			sessionStorage.setItem('docv.catalog', JSON.stringify({ view, query: search.value, y: scrollY }));
		} catch { /* El catálogo sigue disponible sin almacenamiento. */ }
		settings.recent = [name, ...settings.recent.filter(item => item !== name)].slice(0, 20);
		save();
	};
}

search.oninput = showResults;
document.addEventListener('keydown', event => {
	if (event.ctrlKey || event.metaKey || event.altKey) return;
	if (event.key === '/' && event.target !== search) {
		event.preventDefault();
		search.focus();
	} else if (event.key === 'Enter' && event.target === search) {
		list.querySelector('li:not([hidden]) a')?.click();
	}
});

applyTheme();
filter();
if (location.hash === '#volver') {
	try {
		const state = JSON.parse(sessionStorage.getItem('docv.catalog'));
		if (state) {
			search.value = state.query;
			[...tabs].find(tab => tab.dataset.view === state.view)?.click();
			scrollTo(0, state.y);
		}
	} catch { /* Mostrar el catálogo completo si no hay datos válidos. */ }
}
