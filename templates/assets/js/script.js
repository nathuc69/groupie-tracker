/////////////////////////////////////////////////////////////////////////
// Apparition-Disparition des filtres et tagline ////////////////////////

const mmbutt = document.querySelector('#miniMenu-butt');
const tagline = document.querySelector('#tagline');

mmbutt.addEventListener('click', () => {
	const next = mmbutt.getAttribute('data-state') === 'off' ? 'on' : 'off';

	mmbutt.setAttribute('data-state', next);
	mmbutt.setAttribute('aria-pressed', next === 'on');
	//mmbutt.textContent = next === 'on' ? 'Désactiver' : 'Activer';

	tagline.classList.toggle('revealTag');
});