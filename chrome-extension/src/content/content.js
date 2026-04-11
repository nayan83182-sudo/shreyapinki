console.log("DevSphere Content Script Loaded");
// Injects analysis into the GitHub Pull Request UI
const injectUI = () => {
    const prHeader = document.querySelector('.gh-header-title');
    if (prHeader) {
        const badge = document.createElement('span');
        badge.innerText = ' [DevSphere Analyzed] ';
        badge.style.color = 'green';
        prHeader.appendChild(badge);
    }
};
window.addEventListener('load', injectUI);
