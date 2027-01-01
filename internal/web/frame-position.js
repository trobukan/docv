(() => {
	if (parent === window) return;

	const position = Number(new URLSearchParams(location.search).get('docv-position'));
	window.addEventListener('load', async () => {
		await document.fonts.ready;
		if (!location.hash && scrollY === 0 && Number.isFinite(position) && position > 0) {
			scrollTo({ top: position, behavior: 'instant' });
		}
	}, { once: true });

	window.addEventListener('scroll', () => {
		parent.postMessage({ type: 'docv:position', y: scrollY }, location.origin);
	}, { passive: true });
})();
