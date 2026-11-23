(() => {
  const art = document.querySelector(".contact-art");
  const image = art?.querySelector(".contact-art__image");
  if (!art || !image || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

  let frame = null;
  let pointer = { x: 0.5, y: 0.5 };

  const render = () => {
    const rotateY = (pointer.x - 0.5) * 22;
    const rotateX = (0.5 - pointer.y) * 16;
    image.style.setProperty("--tilt-x", `${rotateX.toFixed(2)}deg`);
    image.style.setProperty("--tilt-y", `${rotateY.toFixed(2)}deg`);
    art.style.setProperty("--light-x", `${(pointer.x * 100).toFixed(1)}%`);
    art.style.setProperty("--light-y", `${(pointer.y * 100).toFixed(1)}%`);
    frame = null;
  };

  art.addEventListener("pointermove", event => {
    const bounds = art.getBoundingClientRect();
    pointer = {
      x: Math.min(1, Math.max(0, (event.clientX - bounds.left) / bounds.width)),
      y: Math.min(1, Math.max(0, (event.clientY - bounds.top) / bounds.height))
    };
    if (!frame) frame = requestAnimationFrame(render);
  });

  art.addEventListener("pointerenter", () => art.classList.add("is-active"));
  art.addEventListener("pointerleave", () => {
    art.classList.remove("is-active");
    pointer = { x: 0.5, y: 0.5 };
    if (frame) cancelAnimationFrame(frame);
    frame = requestAnimationFrame(render);
  });
})();
