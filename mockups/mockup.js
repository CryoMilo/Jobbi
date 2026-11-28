// Jobbi mockups: state switcher, seasonal theme switcher, phone tabs.
// Mockup-only helpers; not product code.
(function () {
  const body = document.body;
  const bar = document.querySelector(".mock-states");
  if (bar) bar.insertAdjacentHTML("afterbegin", '<span class="mlabel">Mockup controls:</span>');

  // Each theme owns a mascot folder. Only "default" art exists so far; other themes fall back to it.
  const mascotFolders = { "": "default", songkran: "default", "loy-krathong": "default" };
  function setTheme(name) {
    if (name) document.documentElement.dataset.theme = name; else delete document.documentElement.dataset.theme;
    const folder = mascotFolders[name] || "default";
    document.querySelectorAll("img[data-mascot]").forEach(img => { img.src = `mascot/${folder}/${img.dataset.mascot}.svg`; });
  }

  function press(group, btn) {
    group.forEach(b => b.setAttribute("aria-pressed", String(b === btn)));
  }

  const stateBtns = [...document.querySelectorAll("[data-set]")];
  stateBtns.forEach(btn => btn.addEventListener("click", () => {
    body.dataset.state = btn.dataset.set;
    press(stateBtns, btn);
    if (window.onMockState) window.onMockState(btn.dataset.set);
  }));

  const themeBtns = [...document.querySelectorAll("[data-theme-set]")];
  themeBtns.forEach(btn => btn.addEventListener("click", () => {
    setTheme(btn.dataset.themeSet);
    press(themeBtns, btn);
  }));

  // Phone tabs (tailor page)
  const tabs = [...document.querySelectorAll("[data-tab]")];
  tabs.forEach(tab => tab.addEventListener("click", () => {
    tabs.forEach(t => t.setAttribute("aria-selected", String(t === tab)));
    document.querySelectorAll("[data-pane]").forEach(p => p.classList.toggle("on", p.dataset.pane === tab.dataset.tab));
  }));

  // ?state=longshot&theme=songkran&tab=check presets a view for screenshots (runs after page scripts)
  window.addEventListener("DOMContentLoaded", () => {
    const params = new URLSearchParams(location.search);
    if (params.get("state")) document.querySelector(`[data-set="${params.get("state")}"]`)?.click();
    if (params.get("theme")) document.querySelector(`[data-theme-set="${params.get("theme")}"]`)?.click();
    if (params.get("tab")) document.querySelector(`[data-tab="${params.get("tab")}"]`)?.click();
  });
})();
