//*MARK: createGauge
function createGauge(config) {
	const { prefix, minYear, maxYear, minAngle, maxAngle } = config;

	// Sélecteurs dynamiques
	const graduationsContainer = document.getElementById(prefix + "_graduations");
	const needleStart = document.getElementById(prefix + "_needleStart");
	const needleEnd   = document.getElementById(prefix + "_needleEnd");
	const displayStart = document.getElementById(prefix + "_displayStart");
	const displayEnd   = document.getElementById(prefix + "_displayEnd");
	const sliderEl     = document.getElementById(prefix + "_slider");
	const inputStart   = document.getElementById(prefix + "_inputStart");
	const inputEnd     = document.getElementById(prefix + "_inputEnd");

	// Conversion année → angle
	function yearToAngle(year) {
		const ratio = (year - minYear) / (maxYear - minYear);
		return minAngle + ratio * (maxAngle - minAngle);
	}

	// Génération graduations
	graduationsContainer.innerHTML = "";
	for (let y = minYear; y <= maxYear; y++) {
		const grad = document.createElement("div");
		grad.className = (y % 5 === 0) ? "graduation" : "graduation-small";
		grad.style.transform = `rotate(${yearToAngle(y)}deg)`;
		if (y % 5 === 0) {
			const label = document.createElement("span");
			label.textContent = y;
			grad.appendChild(label);
		}
		graduationsContainer.appendChild(grad);
	}

	// Valeurs initiales (depuis inputs si dispo)
	let startYear = parseInt(inputStart.value, 10);
	let endYear   = parseInt(inputEnd.value, 10);
	if (!Number.isFinite(startYear)) startYear = minYear;
	if (!Number.isFinite(endYear))   endYear   = maxYear;

	// États initiaux
	let currentYearStart = startYear;
	let targetYearStart  = startYear;
	let currentAngleStart = yearToAngle(startYear);
	let targetAngleStart  = currentAngleStart;

	let currentYearEnd = endYear;
	let targetYearEnd  = endYear;
	let currentAngleEnd = yearToAngle(endYear);
	let targetAngleEnd  = currentAngleEnd;

	// Init affichage
	needleStart.style.transform = `rotate(${currentAngleStart}deg)`;
	needleEnd.style.transform   = `rotate(${currentAngleEnd}deg)`;
	displayStart.textContent    = currentYearStart;
	displayEnd.textContent      = currentYearEnd;

	// Slider (créé une seule fois)
	if (!sliderEl.noUiSlider) {
		noUiSlider.create(sliderEl, {
			start: [startYear, endYear],
			connect: true,
			range: { min: minYear, max: maxYear },
			step: 1
		});
	}

	sliderEl.noUiSlider.on("update", (values) => {
		const s = parseInt(values[0], 10);
		const e = parseInt(values[1], 10);

		targetYearStart = s;
		targetAngleStart = yearToAngle(s);

		targetYearEnd = e;
		targetAngleEnd = yearToAngle(e);

		inputStart.value = s;
		inputEnd.value   = e;
	});

	// Animation
	function animate() {
		currentAngleStart += (targetAngleStart - currentAngleStart) * 0.1;
		needleStart.style.transform = `rotate(${currentAngleStart}deg)`;
		currentYearStart += (targetYearStart - currentYearStart) * 0.1;
		displayStart.textContent = Math.round(currentYearStart);

		currentAngleEnd += (targetAngleEnd - currentAngleEnd) * 0.1;
		needleEnd.style.transform = `rotate(${currentAngleEnd}deg)`;
		currentYearEnd += (targetYearEnd - currentYearEnd) * 0.1;
		displayEnd.textContent = Math.round(currentYearEnd);

		requestAnimationFrame(animate);
	}
	animate();
}

//*MARK: Instances
createGauge({
	prefix: "creation",
	minYear: 1955,
	maxYear: 2025,
	minAngle: -30,
	maxAngle: 30
});

createGauge({
	prefix: "firstAlbum",
	minYear: 1955,
	maxYear: 2025,
	minAngle: -30,
	maxAngle: 30
});
