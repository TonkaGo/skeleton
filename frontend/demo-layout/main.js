// demo-layout entry: styles and the small site script.
import "./sass/site.scss";

// Mobile navigation: buttons with data-nav-toggle fold the site nav.
document.querySelectorAll<HTMLElement>("[data-nav-toggle]").forEach((button) => {
  button.addEventListener("click", () => {
    document.body.classList.toggle("nav-open");
  });
});
