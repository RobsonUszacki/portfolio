const containers = document.querySelectorAll('.project-card');

containers.forEach(container => {
  const card = container.querySelector('.project-hover-card');
  const toggle = container.querySelector('.project-details-toggle');

  toggle.addEventListener('click', () => {
    const expanded = toggle.getAttribute('aria-expanded') === 'true';
    toggle.setAttribute('aria-expanded', String(!expanded));
    card.hidden = expanded;
    toggle.textContent = expanded ? toggle.dataset.show : toggle.dataset.hide;
  });

  const OFFSET = 20;

  container.addEventListener('mousemove', (event) => {
    const cardWidth = card.offsetWidth;
    const cardHeight = card.offsetHeight;
    const mouseX = event.clientX;
    const mouseY = event.clientY;

    const viewportWidth = window.innerWidth;
    const viewportHeight = window.innerHeight;

    let left = mouseX + OFFSET;
    let top = mouseY + OFFSET;

    if (left + cardWidth > viewportWidth) {
      left = mouseX - cardWidth - OFFSET;
    }

    if (top + cardHeight > viewportHeight) {
      top = viewportHeight - cardHeight - OFFSET;
    }

    card.style.left = `${left}px`;
    card.style.top = `${top}px`;
    card.style.visibility = 'visible';
    card.style.opacity = '1';
  });

  container.addEventListener('mouseleave', () => {
    card.style.visibility = 'hidden';
    card.style.opacity = '0';
  });
});
