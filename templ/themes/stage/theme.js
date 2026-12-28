/* stage theme — scale-to-fit + capture mode.
 *
 * Appended after the default navigation.js, which already handles slide
 * .active toggling, keyboard navigation, and hash routing. This adds only
 * scaling of the fixed 1280x720 stage to the viewport, and a `?capture=1`
 * mode that hides chrome and disables animations.
 */
(function () {
  function fit() {
    var s = Math.min(window.innerWidth / 1280, window.innerHeight / 720);
    document.documentElement.style.setProperty('--scale', s);
  }
  window.addEventListener('resize', fit);
  fit();

  if (location.search.indexOf('capture=1') !== -1 || location.hash.indexOf('capture') !== -1) {
    document.body.classList.add('capture');
  }
})();
