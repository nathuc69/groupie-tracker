/////////////////////////////////////////////////////////////////////////
// Apparition-Disparition des filtres et tagline ////////////////////////

const togbutt = document.querySelector('#toggle-butt');
const mmbutt = document.querySelector('#miniMenu-butt');
const tagline = document.querySelector('#tagline');

togbutt.addEventListener('click', () => {
	const next = togbutt.getAttribute('data-state') === 'off' ? 'on' : 'off';

	togbutt.setAttribute('data-state', next);
	togbutt.setAttribute('aria-pressed', next === 'on');
	//togbutt.textContent = next === 'on' ? 'Désactiver' : 'Activer';

	document.body.classList.toggle('translateBody');

});
mmbutt.addEventListener('click', () => {
	const next = mmbutt.getAttribute('data-state') === 'off' ? 'on' : 'off';

	mmbutt.setAttribute('data-state', next);
	mmbutt.setAttribute('aria-pressed', next === 'on');
	//mmbutt.textContent = next === 'on' ? 'Désactiver' : 'Activer';

	tagline.classList.toggle('revealTag');
});

/////////////////////////////////////////////////////////////////////////
// Retour en haut ///////////////////////////////////////////////////////

const b2t = document.querySelector('#back2top');
const rewindSound = document.querySelector('#rewindSound');

function scrollFunction() {
	if (document.body.scrollTop > 900 || document.documentElement.scrollTop > 900) {
		b2t.classList.add('revealB2T')
	} else {
		b2t.classList.remove('revealB2T')
	}
}
//--- bonus : contrôle de la vitesse du retour en haut -----//
function smoothScrollToTop(duration = 1000) {
    const start = window.scrollY;
    const startTime = performance.now();

    function scrollStep(currentTime) {
        const elapsed = currentTime - startTime;
        const progress = Math.min(elapsed / duration, 1);
        const ease = 1 - Math.pow(1 - progress, 3); // easeOutCubic

        window.scrollTo(0, start * (1 - ease));

        if (progress < 1) {
            requestAnimationFrame(scrollStep);
        }
    }

    requestAnimationFrame(scrollStep);
}
//----------------------------------------------------------//

window.onscroll = function() {scrollFunction()};

// pour faire défiler vers le haut une fois le bouton cliqué :
b2t.onclick = function() {
	// Ajoute l'animation
	/*b2t.classList.add('rewinding');*/

	// Ajoute le son
	/*rewindSound.currentTime = 0;
	rewindSound.play();*/

	// scrollback initial:
	/*window.scrollTo({
		top: 0,
		behavior: 'smooth'
	})*/
	// scrollback avec le bonus:
	smoothScrollToTop(1000); // durée en ms
	
	// Retire l'animation après 1.5s
	/*setTimeout(() => {
		b2t.classList.remove('rewinding');
	}, 1500);*/
};

/////////////////////////////////////////////////////////////////////////
// Affichage des dimensions du viewport /////////////////////////////////

const dims = document.querySelector('#viewportDim');

function getViewportSize() {
	const w = window.innerWidth;
	const h = window.innerHeight;
	dims.textContent = `${w} x ${h}`;
}
// appel initial de la fonction:
getViewportSize();
// mise à jour en temps réél:
window.addEventListener("resize", getViewportSize);
