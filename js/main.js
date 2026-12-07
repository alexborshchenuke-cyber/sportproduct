(() => {
  "use strict";

  const products = window.VOLT_PRODUCTS || {};
  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];
  const formatPrice = value => `${new Intl.NumberFormat("ru-RU").format(value)} ₽`;
  const escapeHtml = value => String(value).replace(/[&<>'"]/g, char => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&#39;", '"': "&quot;" })[char]);
  const plural = (number, forms) => {
    const n = Math.abs(number) % 100;
    const last = n % 10;
    if (n > 10 && n < 20) return forms[2];
    if (last > 1 && last < 5) return forms[1];
    if (last === 1) return forms[0];
    return forms[2];
  };
  const readStorage = (key, fallback) => {
    try { return JSON.parse(localStorage.getItem(key)) ?? fallback; }
    catch { return fallback; }
  };
  const writeStorage = (key, value) => {
    try { localStorage.setItem(key, JSON.stringify(value)); }
    catch { /* The shop remains usable when storage is unavailable. */ }
  };
  const postJSON = async (url, payload) => {
    const response = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || "Ошибка сервера");
    return data;
  };

  const storedCart = readStorage("volt-cart-v1", {});
  let cart = Object.fromEntries(Object.entries(storedCart).filter(([id, item]) => products[id] && item && Number.isFinite(item.qty) && item.qty > 0).map(([id, item]) => [id, { qty: Math.min(99, Math.floor(item.qty)), option: String(item.option || products[id].options[0]) }]));
  let favorites = readStorage("volt-favorites-v1", []).filter(id => products[id]);
  let comparison = readStorage("volt-compare-v1", []).filter(id => products[id]).slice(0, 3);
  let refreshOrderSummary = () => {};
  let refreshCatalog = () => {};
  let refreshCartPage = () => {};
  let refreshCompare = () => {};

  function showToast(message) {
    const region = $("[data-toast-region]");
    if (!region) return;
    const toast = document.createElement("div");
    toast.className = "app-toast";
    toast.setAttribute("role", "status");
    toast.innerHTML = '<svg class="icon" aria-hidden="true"><use href="#i-check"/></svg><span></span>';
    $("span", toast).textContent = message;
    region.append(toast);
    window.setTimeout(() => toast.remove(), 3500);
  }

  function saveRecord(key, record) {
    const records = readStorage(key, []);
    records.unshift(record);
    writeStorage(key, records.slice(0, 10));
  }

  function cartQuantity() {
    return Object.values(cart).reduce((total, item) => total + item.qty, 0);
  }

  function cartSubtotal() {
    return Object.entries(cart).reduce((total, [id, item]) => total + products[id].price * item.qty, 0);
  }

  function addToCart(id, quantity = 1, option = null) {
    if (!products[id]) return;
    const current = cart[id];
    cart[id] = {
      qty: Math.min(99, (current?.qty || 0) + quantity),
      option: option || current?.option || products[id].options[0]
    };
    writeStorage("volt-cart-v1", cart);
    renderCart();
    showToast(`${products[id].name} добавлен в корзину`);
  }

  function renderCart() {
    const count = cartQuantity();
    $$('[data-cart-count]').forEach(element => { element.textContent = count; });
    $$('[data-cart-title-count]').forEach(element => { element.textContent = count ? `· ${count}` : ""; });
    refreshOrderSummary();
    refreshCartPage();
  }

  function initCartPage() {
    const container = $("[data-cart-page-items]");
    if (!container) return;
    refreshCartPage = () => {
      const entries = Object.entries(cart);
      const subtotal = cartSubtotal();
      const delivery = !entries.length || subtotal >= 10000 ? 0 : 590;
      container.innerHTML = entries.length ? entries.map(([id, item]) => {
        const product = products[id];
        return `<article class="cart-page-item"><a class="cart-page-item__media" href="product.html?id=${id}"><img src="${product.image}" alt="${escapeHtml(product.alt)}" width="180" height="150"></a><div class="cart-page-item__info"><span class="product-card__category">${escapeHtml(product.category)}</span><h2><a href="product.html?id=${id}">${escapeHtml(product.name)}</a></h2><p>Вариант: ${escapeHtml(item.option)}</p><strong>${formatPrice(product.price)} / шт.</strong></div><div class="cart-page-item__controls"><div class="cart-item__controls"><button class="quantity-button" type="button" data-cart-action="decrease" data-id="${id}" aria-label="Уменьшить количество ${escapeHtml(product.name)}"><svg class="icon icon--sm"><use href="#i-minus"/></svg></button><span aria-label="Количество: ${item.qty}">${item.qty}</span><button class="quantity-button" type="button" data-cart-action="increase" data-id="${id}" aria-label="Увеличить количество ${escapeHtml(product.name)}"><svg class="icon icon--sm"><use href="#i-plus"/></svg></button></div><strong class="cart-page-item__total">${formatPrice(product.price * item.qty)}</strong></div><button class="cart-item__remove cart-page-item__remove" type="button" data-cart-action="remove" data-id="${id}" aria-label="Удалить ${escapeHtml(product.name)}"><svg class="icon"><use href="#i-trash"/></svg></button></article>`;
      }).join("") : '<div class="cart-empty cart-page-empty"><div><div class="cart-empty__icon"><svg class="icon icon--lg"><use href="#i-bag"/></svg></div><h2 class="h4">В корзине пока пусто</h2><p class="text-muted-custom">Выберите экипировку в каталоге — она появится здесь.</p><a class="button button--primary" href="catalog.html">Перейти в каталог</a></div></div>';
      $("[data-cart-page-subtotal]").textContent = formatPrice(subtotal);
      $("[data-cart-page-delivery]").textContent = delivery ? formatPrice(delivery) : "Бесплатно";
      $("[data-cart-page-total]").textContent = formatPrice(subtotal + delivery);
      const checkout = $("[data-cart-checkout]");
      checkout.classList.toggle("disabled", !entries.length);
      checkout.setAttribute("aria-disabled", String(!entries.length));
    };
  }

  function categoryKey(id) {
    const category = products[id].category;
    if (category.includes("Кроссовки")) return "shoes";
    if (category.includes("Тренировки")) return "training";
    if (category.includes("Outdoor")) return "outdoor";
    if (category.includes("Игры")) return "games";
    return "gadgets";
  }

  function renderCompareButtons() {
    $$('[data-compare]').forEach(button => {
      const active = comparison.includes(button.dataset.compare);
      const isProductPage = button.classList.contains("product-info__compare");
      button.setAttribute("aria-pressed", String(active));
      button.textContent = active ? "В сравнении ✓" : (isProductPage ? "Добавить в сравнение" : "Сравнить");
    });
    const compareLink = $("[data-catalog-compare]");
    if (compareLink) {
      const count = comparison.length;
      compareLink.hidden = count === 0;
      const countEl = $("[data-compare-count]", compareLink);
      if (countEl) countEl.textContent = String(count);
    }
  }

  function toggleCompare(id) {
    if (!products[id]) return;
    if (comparison.includes(id)) {
      comparison = comparison.filter(item => item !== id);
    } else {
      if (comparison.length && categoryKey(comparison[0]) !== categoryKey(id)) {
        showToast("Сравнивать можно только товары одной категории");
        return;
      }
      if (comparison.length >= 3) {
        showToast("Можно сравнить не более трёх товаров");
        return;
      }
      comparison.push(id);
      showToast(`${products[id].name} добавлен к сравнению`);
    }
    writeStorage("volt-compare-v1", comparison);
    renderCompareButtons();
    refreshCompare();
  }

  function initCompare() {
    const container = $("[data-compare-content]");
    document.addEventListener("click", event => {
      const button = event.target.closest("[data-compare]");
      if (button) toggleCompare(button.dataset.compare);
      const remove = event.target.closest("[data-compare-remove]");
      if (remove) toggleCompare(remove.dataset.compareRemove);
    });
    $("[data-compare-clear]")?.addEventListener("click", () => {
      comparison = [];
      writeStorage("volt-compare-v1", comparison);
      renderCompareButtons();
      refreshCompare();
    });
    if (!container) return;
    refreshCompare = () => {
      if (!comparison.length) {
        container.innerHTML = '<div class="compare-empty"><div class="cart-empty__icon"><svg class="icon icon--lg"><use href="#i-compare"/></svg></div><h2 class="h4">Пока нечего сравнивать</h2><p class="text-muted-custom">Нажмите «Сравнить» на карточках товаров одной категории.</p><a class="button button--primary" href="catalog.html">Выбрать товары</a></div>';
        return;
      }
      const selected = comparison.map(id => products[id]);
      const specNames = [...new Set(selected.flatMap(product => Object.keys(product.specs)))];
      const headers = selected.map(product => `<th scope="col"><img src="${product.image}" alt="${escapeHtml(product.alt)}" width="240" height="170"><a href="product.html?id=${product.id}">${escapeHtml(product.name)}</a><button type="button" data-compare-remove="${product.id}" aria-label="Убрать ${escapeHtml(product.name)} из сравнения">Убрать ×</button></th>`).join("");
      const row = (name, getValue) => `<tr><th scope="row">${escapeHtml(name)}</th>${selected.map(product => `<td>${getValue(product)}</td>`).join("")}</tr>`;
      const specRows = specNames.map(name => row(name, product => escapeHtml(product.specs[name] || "—"))).join("");
      container.innerHTML = `${selected.length === 1 ? '<div class="alert alert--accent mb-3">Добавьте ещё одну модель этой категории, чтобы увидеть различия.</div>' : ""}<div class="compare-table-wrap"><table class="table compare-table"><thead><tr><th scope="col">Характеристика</th>${headers}</tr></thead><tbody>${row("Цена", product => `<strong class="text-accent">${formatPrice(product.price)}</strong>`)}${row("Рейтинг", product => `★ ${product.rating} · ${product.reviews} ${plural(product.reviews, ["отзыв", "отзыва", "отзывов"])}`)}${row("Варианты", product => escapeHtml(product.options.join(", ")))}${specRows}${row("Заказ", product => `<button class="button button--primary button--sm" type="button" data-add-to-cart="${product.id}">В корзину</button>`)}</tbody></table></div>`;
    };
  }

  function updateFavoriteButtons() {
    $$('[data-favorites-count]').forEach(element => { element.textContent = favorites.length; });
    $$('[data-favorite]').forEach(button => {
      const active = favorites.includes(button.dataset.favorite);
      const product = products[button.dataset.favorite];
      button.setAttribute("aria-pressed", String(active));
      button.setAttribute("aria-label", active ? `Удалить ${product?.name || "товар"} из избранного` : `Добавить ${product?.name || "товар"} в избранное`);
    });
  }

  function renderFavorites() {
    updateFavoriteButtons();
    refreshCatalog();
  }

  function toggleFavorite(id) {
    if (!products[id]) return;
    if (favorites.includes(id)) {
      favorites = favorites.filter(item => item !== id);
      showToast(`${products[id].name} удалён из избранного`);
    } else {
      favorites.push(id);
      showToast(`${products[id].name} сохранён в избранном`);
    }
    writeStorage("volt-favorites-v1", favorites);
    renderFavorites();
  }

  function initNavigation() {
    const toggle = $("[data-menu-toggle]");
    const menu = $("#siteMenu");
    if (toggle && menu) {
      const closeMenu = () => {
        menu.classList.remove("is-open");
        toggle.setAttribute("aria-expanded", "false");
        toggle.setAttribute("aria-label", "Открыть меню");
      };
      toggle.addEventListener("click", () => {
        const open = menu.classList.toggle("is-open");
        toggle.setAttribute("aria-expanded", String(open));
        toggle.setAttribute("aria-label", open ? "Закрыть меню" : "Открыть меню");
      });
      $$("a", menu).forEach(link => link.addEventListener("click", closeMenu));
      document.addEventListener("keydown", event => { if (event.key === "Escape") closeMenu(); });
    }
    const backToTop = $("[data-back-to-top]");
    if (backToTop) {
      const update = () => backToTop.classList.toggle("is-visible", window.scrollY > 650);
      window.addEventListener("scroll", update, { passive: true });
      update();
      backToTop.addEventListener("click", () => window.scrollTo({ top: 0, behavior: "smooth" }));
    }
  }

  function setDateLimits() {
    const now = new Date();
    const tomorrow = new Date(now);
    tomorrow.setDate(now.getDate() + 1);
    const toInputDate = date => {
      const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
      return local.toISOString().split("T")[0];
    };
    $$('input[type="date"]').forEach(input => {
      input.min = toInputDate(now);
      if (!input.value) input.value = toInputDate(tomorrow);
    });
  }

  function initForms() {
    setDateLimits();
    const quickForm = $("#quickOrderForm");
    if (quickForm) {
      quickForm.addEventListener("submit", async event => {
        event.preventDefault();
        quickForm.classList.add("was-validated");
        if (!quickForm.checkValidity()) return;
        const data = Object.fromEntries(new FormData(quickForm));
        const payload = { productId: data.product, name: data.name, email: data.email || "", phone: data.phone, date: data.date || "", comment: data.comment || "" };
        try {
          await postJSON("/api/quick-orders", payload);
        } catch {
          saveRecord("volt-requests-v1", { type: "Быстрый заказ", data, createdAt: new Date().toISOString() });
        }
        $("[data-form-success]", quickForm)?.classList.remove("d-none");
        window.setTimeout(() => {
          const modalElement = $("#quickOrderModal");
          if (modalElement && window.bootstrap) bootstrap.Modal.getOrCreateInstance(modalElement).hide();
          quickForm.reset();
          quickForm.classList.remove("was-validated");
          $("[data-form-success]", quickForm)?.classList.add("d-none");
          setDateLimits();
        }, 1600);
      });
    }
    const contactForm = $("#contactForm");
    if (contactForm) {
      contactForm.addEventListener("submit", async event => {
        event.preventDefault();
        contactForm.classList.add("was-validated");
        if (!contactForm.checkValidity()) return;
        const data = Object.fromEntries(new FormData(contactForm));
        try {
          await postJSON("/api/feedback", { name: data.name, email: data.email, topic: data.topic, message: data.message });
        } catch {
          saveRecord("volt-requests-v1", { type: "Обратная связь", data, createdAt: new Date().toISOString() });
        }
        contactForm.reset();
        contactForm.classList.remove("was-validated");
        $("[data-form-success]", contactForm)?.classList.remove("d-none");
      });
    }
    $$('[data-newsletter-form]').forEach(form => {
      form.addEventListener("submit", async event => {
        event.preventDefault();
        form.classList.add("was-validated");
        if (!form.checkValidity()) return;
        const email = new FormData(form).get("email");
        try {
          await postJSON("/api/newsletter", { email });
        } catch {
          saveRecord("volt-subscribers-v1", { email, createdAt: new Date().toISOString() });
        }
        form.reset();
        form.classList.remove("was-validated");
        showToast("Промокод START15 — скидка 15% на первый заказ");
      });
    });
  }

  function initCatalog() {
    const grid = $("#catalogGrid");
    if (!grid) return;
    const form = $("#filtersForm");
    const search = $("#catalog-search");
    const sort = $("#catalogSort");
    const range = $("#priceRange");
    const output = $("#priceOutput");
    const count = $("#catalogCount");
    const empty = $("#catalogEmpty");
    const params = new URLSearchParams(window.location.search);
    const category = params.get("category");
    if (category) {
      const checkbox = $(`input[name="category"][value="${CSS.escape(category)}"]`, form);
      if (checkbox) checkbox.checked = true;
    }
    if (params.get("q") && search) search.value = params.get("q").slice(0, 100);
    if (params.get("favorites") === "1") $("#filterFavorites").checked = true;

    const cardHTML = product => {
      const oldPrice = product.oldPrice ? `<span class="product-card__old-price">${formatPrice(product.oldPrice)}</span>` : "";
      const badge = product.badge ? `<span class="product-card__badge${product.isNew ? " product-card__badge--violet" : ""}">${escapeHtml(product.badge)}</span>` : "";
      return `<article class="product-card card" data-product-card="${product.id}"><a class="product-card__media" href="product.html?id=${product.id}">${badge}<img class="product-card__image" src="${escapeHtml(product.image)}" alt="${escapeHtml(product.alt)}" loading="lazy" width="800" height="650"></a><button class="icon-button product-card__favorite" type="button" data-favorite="${product.id}" aria-label="Добавить ${escapeHtml(product.name)} в избранное" aria-pressed="false"><svg class="icon"><use href="#i-heart"/></svg></button><div class="product-card__body"><span class="product-card__category">${escapeHtml(product.category)}</span><h2 class="product-card__title"><a href="product.html?id=${product.id}">${escapeHtml(product.name)}</a></h2><div class="product-card__meta"><span class="product-card__rating">★ ${product.rating}</span><span>· ${product.reviews} ${plural(product.reviews, ["отзыв", "отзыва", "отзывов"])}</span></div><button class="compare-toggle" type="button" data-compare="${product.id}" aria-pressed="false">Сравнить</button><div class="product-card__footer"><p class="product-card__price">${formatPrice(product.price)}${oldPrice}</p><button class="button button--primary button--sm product-card__cart" type="button" data-add-to-cart="${product.id}">В корзину</button></div></div></article>`;
    };

    const applyFilters = async () => {
      const categories = $$('input[name="category"]:checked', form).map(input => input.value);
      const query = search.value.trim().toLocaleLowerCase("ru");
      const maxPrice = Number(range.value);
      const favoritesOnly = $("#filterFavorites").checked;
      const discountOnly = $("#filterDiscount").checked;
      const newOnly = $("#filterNew").checked;
      output.textContent = formatPrice(maxPrice);

      const queryParams = new URLSearchParams({ maxPrice: String(maxPrice), sort: sort.value, limit: "100" });
      if (categories.length) queryParams.set("category", categories.join(","));
      if (query) queryParams.set("q", query);
      if (discountOnly) queryParams.set("discount", "1");
      if (newOnly) queryParams.set("new", "1");

      let items;
      try {
        const response = await fetch(`/api/products?${queryParams}`);
        if (!response.ok) throw new Error("API unavailable");
        items = (await response.json()).items;
        if (favoritesOnly) items = items.filter(product => favorites.includes(product.id));
      } catch {
        items = Object.values(products).filter(product =>
          (!categories.length || categories.includes(categoryKey(product.id))) &&
          product.price <= maxPrice &&
          (!query || `${product.name} ${product.category}`.toLocaleLowerCase("ru").includes(query)) &&
          (!favoritesOnly || favorites.includes(product.id)) &&
          (!discountOnly || product.oldPrice) &&
          (!newOnly || product.isNew)
        );
      }
      items = [...items].sort((a, b) => {
        if (sort.value === "price-asc") return a.price - b.price;
        if (sort.value === "price-desc") return b.price - a.price;
        if (sort.value === "name") return a.name.localeCompare(b.name, "ru");
        return b.reviews - a.reviews;
      });
      count.textContent = `${items.length} ${plural(items.length, ["товар", "товара", "товаров"])}`;
      grid.innerHTML = items.map(cardHTML).join("");
      empty.hidden = items.length > 0;
      updateFavoriteButtons();
      renderCompareButtons();
    };
    refreshCatalog = applyFilters;
    form.addEventListener("input", applyFilters);
    form.addEventListener("change", applyFilters);
    search.addEventListener("input", applyFilters);
    sort.addEventListener("change", applyFilters);
    $$('[data-filter-reset]').forEach(button => button.addEventListener("click", () => {
      form.reset();
      search.value = "";
      sort.value = "popular";
      window.history.replaceState({}, "", "catalog.html");
      applyFilters();
    }));
    const filters = $("#catalogFilters");
    const filterToggle = $("[data-filters-toggle]");
    filterToggle?.addEventListener("click", () => {
      const open = filters.classList.toggle("is-open");
      filterToggle.setAttribute("aria-expanded", String(open));
    });
    $("[data-filters-close]")?.addEventListener("click", () => {
      filters.classList.remove("is-open");
      filterToggle?.setAttribute("aria-expanded", "false");
      filterToggle?.focus();
    });
    applyFilters();
  }

  function initProduct() {
    const title = $("[data-product-title]");
    if (!title) return;
    const id = new URLSearchParams(window.location.search).get("id");
    const product = products[id] || products["volt-flux"];
    const productReviews = {
      "volt-flux": [["Алексей", "Мягкие и лёгкие. На десятке стопа не устала, размер точный."], ["Мария", "Хорошее сцепление после дождя и заметный цвет."]],
      "aero-city": [["Олег", "Удобные на весь день, хорошо сидят и не выглядят слишком спортивно."], ["Анна", "Лёгкие, аккуратные, быстро разносились."]],
      "trail-peak": [["Денис", "Уверенно держат на мокром грунте, мысок хорошо защищён."], ["Ирина", "Стабильные на спусках, нога не скользит внутри."]],
      "pulse-watch": [["Никита", "Пульс и маршрут записывает точно, заряда хватает надолго."], ["София", "Понятные экраны тренировок и удобный ремешок."]],
      "vector-bike": [["Артём", "Комфортная посадка и плавное переключение скоростей."], ["Елена", "Лёгкий для города, тормоза уверенно работают."]],
      "orbit-pack": [["Михаил", "Ноутбук и форма помещаются, спина не устаёт."], ["Дарья", "Много удобных карманов и хорошие мягкие лямки."]],
      "force-dumbbell": [["Павел", "Вес меняется быстро, фиксаторы держат надёжно."], ["Юлия", "Рукоятка не скользит, для дома — отличный вариант."]],
      "flow-mat": [["Ксения", "Ладони не скользят, толщины достаточно для коленей."], ["Роман", "Лёгкий, не скручивается и удобен для растяжки."]],
      "street-ball": [["Тимур", "Хороший хват и понятный отскок на уличном покрытии."], ["Лев", "Давление держит стабильно, покрытие крепкое."]],
      "smash-racket": [["Вера", "Манёвренная, удары получаются контролируемыми."], ["Григорий", "Комфортная рукоятка и приятный баланс."]]
    };
    let selectedOption = product.options[Math.min(2, product.options.length - 1)];
    document.title = `${product.name} — купить в VOLT`;
    title.textContent = product.name;
    $("[data-product-breadcrumb]").textContent = product.name;
    $("[data-product-category]").textContent = product.category;
    $("[data-product-price]").textContent = formatPrice(product.price);
    const oldPrice = $("[data-product-old-price]");
    oldPrice.textContent = product.oldPrice ? formatPrice(product.oldPrice) : "";
    oldPrice.hidden = !product.oldPrice;
    $("[data-product-rating]").textContent = `${product.rating} · ${product.reviews} ${plural(product.reviews, ["отзыв", "отзыва", "отзывов"])}`;
    $("[data-product-description]").textContent = product.description;
    $("[data-product-long-description]").textContent = product.longDescription;
    $("[data-product-badge]").textContent = product.badge;
    const mainImage = $("#productMainImage");
    mainImage.src = product.image;
    mainImage.alt = product.alt;
    const galleryButtons = $$(".product-gallery__thumb");
    galleryButtons.forEach((button, index) => {
      const image = product.id === "volt-flux" && index === 1 ? "assets/images/hero-shoe-sm.jpg" : product.image;
      button.dataset.galleryImage = image;
      $("img", button).src = image;
      $("img", button).alt = product.alt;
      button.classList.toggle("active", index === 0);
    });
    const options = $("[data-size-options]");
    options.innerHTML = product.options.map(option => `<button class="size-option${option === selectedOption ? " active" : ""}" type="button" aria-pressed="${option === selectedOption}" data-option="${escapeHtml(option)}">${escapeHtml(option)}</button>`).join("");
    if (product.options.length === 1) selectedOption = product.options[0];
    $(".product-info__option-header > span").textContent = product.category.includes("Кроссовки") ? "Выберите размер" : "Выберите вариант";
    $('[data-bs-target="#sizeModal"]').hidden = !product.category.includes("Кроссовки");
    $("[data-product-specs]").innerHTML = Object.entries(product.specs).map(([name, value]) => `<tr><th scope="row">${escapeHtml(name)}</th><td>${escapeHtml(value)}</td></tr>`).join("");
    const favorite = $("[data-product-favorite]");
    favorite.dataset.favorite = product.id;
    const quick = $("[data-product-quick]");
    quick.dataset.quickOrder = product.id;
    $("[data-product-compare]").dataset.compare = product.id;
    $("[data-review-score]").textContent = product.rating;
    $("[data-review-count]").textContent = `${product.reviews} ${plural(product.reviews, ["отзыв", "отзыва", "отзывов"])}`;
    $("[data-product-reviews]").innerHTML = (productReviews[product.id] || []).map(([author, text]) => `<article class="review-card"><div class="review-card__top"><strong>${author}</strong><span aria-label="Оценка 5 из 5">★★★★★</span></div><p>${text}</p><span class="review-card__label">Проверенная покупка</span></article>`).join("");
    $("[data-product-add]").addEventListener("click", () => addToCart(product.id, 1, selectedOption));
    options.addEventListener("click", event => {
      const button = event.target.closest("[data-option]");
      if (!button) return;
      selectedOption = button.dataset.option;
      $$('[data-option]', options).forEach(option => {
        const active = option === button;
        option.classList.toggle("active", active);
        option.setAttribute("aria-pressed", String(active));
      });
    });
    galleryButtons.forEach(button => button.addEventListener("click", () => {
      mainImage.src = button.dataset.galleryImage;
      galleryButtons.forEach(item => item.classList.toggle("active", item === button));
    }));
  }

  function initOrder() {
    const form = $("#checkoutForm");
    if (!form) return;
    let promoRate = 0;
    const deliveryInputs = $$('input[name="delivery"]', form);
    const addressBlock = $("[data-delivery-address]");
    const pickupBlock = $("[data-pickup-select]");
    const submit = $("[data-checkout-submit]");
    const emptyAlert = $("[data-checkout-empty]");

    const updateDeliveryFields = () => {
      const pickup = $('input[name="delivery"]:checked', form).value === "pickup";
      addressBlock.classList.toggle("d-none", pickup);
      pickupBlock.classList.toggle("d-none", !pickup);
      $$('input', addressBlock).forEach(input => { input.disabled = pickup; });
      $("#pickupStore").disabled = !pickup;
      refreshOrderSummary();
    };

    refreshOrderSummary = () => {
      const itemsContainer = $("[data-order-items]");
      const entries = Object.entries(cart);
      const subtotal = cartSubtotal();
      const discount = Math.round(subtotal * promoRate);
      const pickup = $('input[name="delivery"]:checked', form)?.value === "pickup";
      const delivery = !entries.length || pickup || subtotal >= 10000 ? 0 : 590;
      itemsContainer.innerHTML = entries.length ? entries.map(([id, item]) => {
        const product = products[id];
        return `<div class="order-summary__item"><img class="order-summary__image" src="${product.image}" alt="${escapeHtml(product.alt)}" width="60" height="60"><div><strong>${escapeHtml(product.name)}</strong><br><span class="text-muted-custom">${item.qty} × ${formatPrice(product.price)} · ${escapeHtml(item.option)}</span></div><strong>${formatPrice(product.price * item.qty)}</strong></div>`;
      }).join("") : '<div class="order-summary__empty">Корзина пуста. <a class="text-accent" href="catalog.html">Выберите экипировку</a>, чтобы продолжить оформление.</div>';
      $("[data-order-subtotal]").textContent = formatPrice(subtotal);
      $("[data-order-discount]").textContent = `−${formatPrice(discount)}`;
      $("[data-order-delivery]").textContent = delivery ? formatPrice(delivery) : "Бесплатно";
      $("[data-order-total]").textContent = formatPrice(Math.max(0, subtotal - discount + delivery));
      submit.disabled = !entries.length;
      emptyAlert.classList.toggle("d-none", entries.length > 0);
    };

    deliveryInputs.forEach(input => input.addEventListener("change", updateDeliveryFields));
    $("[data-apply-promo]").addEventListener("click", () => {
      const input = $("#promoCode");
      if (input.value.trim().toUpperCase() === "START15") {
        promoRate = 0.15;
        showToast("Промокод применён: скидка 15%");
      } else {
        promoRate = 0;
        showToast("Промокод не найден. Попробуйте START15");
      }
      refreshOrderSummary();
    });
    form.addEventListener("submit", async event => {
      event.preventDefault();
      form.classList.add("was-validated");
      if (!form.checkValidity() || !cartQuantity()) return;
      const data = Object.fromEntries(new FormData(form));
      const items = Object.entries(cart).map(([id, item]) => ({ id, qty: item.qty, option: item.option }));
      const payload = {
        name: data.name, surname: data.surname, email: data.email, phone: data.phone,
        delivery: data.delivery, city: data.city || "", address: data.address || "", date: data.date || "",
        pickupStore: data.pickupStore || "", payment: data.payment, comment: data.comment || "",
        promoCode: $("#promoCode").value.trim(), items
      };
      let orderNumber = `V-${Date.now().toString().slice(-6)}`;
      try {
        const result = await postJSON("/api/orders", payload);
        orderNumber = result.order.orderNumber;
      } catch {
        saveRecord("volt-orders-v1", {
          number: orderNumber,
          customer: data,
          items: cart,
          total: $("[data-order-total]").textContent,
          createdAt: new Date().toISOString()
        });
      }
      $("[data-order-number]").textContent = orderNumber;
      cart = {};
      writeStorage("volt-cart-v1", cart);
      renderCart();
      bootstrap.Modal.getOrCreateInstance($("#orderSuccessModal")).show();
      form.reset();
      form.classList.remove("was-validated");
      promoRate = 0;
      $("#promoCode").value = "";
      updateDeliveryFields();
      setDateLimits();
    });
    updateDeliveryFields();
  }

  function initMap() {
    const map = $(".map-shell");
    if (!map) return;
    const locations = {
      office: { title: "VOLT Headquarters · Центральный офис", address: "Улица Тверская, 12 · Пн–Пт, 09:00–19:00", ll: "37.609000%2C55.760200" },
      arena: { title: "VOLT Arena · Флагманский магазин", address: "Улица Арбат, 24 · ежедневно, 09:00–22:00", ll: "37.593500%2C55.750000" },
      motion: { title: "VOLT Motion · Городской магазин", address: "Ленинский проспект, 30 · ежедневно, 10:00–21:00", ll: "37.586000%2C55.698000" }
    };
    const markers = "37.609000%2C55.760200%2Cpm2rdm~37.593500%2C55.750000%2Cpm2gnm~37.586000%2C55.698000%2Cpm2vvm";
    const selectLocation = (id, scroll = false) => {
      if (!locations[id]) return;
      $$('[data-location]').forEach(element => element.classList.toggle("active", element.dataset.location === id));
      $$('[data-location-card]').forEach(element => element.classList.toggle("active", element.dataset.locationCard === id));
      $("[data-map-title]").textContent = locations[id].title;
      $("[data-map-address]").textContent = locations[id].address;
      $("[data-yandex-map]").src = `https://yandex.ru/map-widget/v1/?ll=${locations[id].ll}&z=15&pt=${markers}`;
      if (scroll) map.scrollIntoView({ behavior: "smooth", block: "center" });
    };
    $$('[data-location]').forEach(element => {
      element.addEventListener("click", () => selectLocation(element.dataset.location, !element.classList.contains("map-marker")));
      element.addEventListener("keydown", event => {
        if (event.key === "Enter" || event.key === " ") {
          event.preventDefault();
          selectLocation(element.dataset.location);
        }
      });
    });
  }

  document.addEventListener("click", event => {
    const addButton = event.target.closest("[data-add-to-cart]");
    if (addButton) addToCart(addButton.dataset.addToCart);
    const favoriteButton = event.target.closest("[data-favorite]");
    if (favoriteButton) toggleFavorite(favoriteButton.dataset.favorite);
    const cartButton = event.target.closest("[data-cart-action]");
    if (cartButton) {
      const id = cartButton.dataset.id;
      if (!cart[id]) return;
      if (cartButton.dataset.cartAction === "increase") cart[id].qty = Math.min(99, cart[id].qty + 1);
      if (cartButton.dataset.cartAction === "decrease") {
        cart[id].qty -= 1;
        if (cart[id].qty <= 0) delete cart[id];
      }
      if (cartButton.dataset.cartAction === "remove") delete cart[id];
      writeStorage("volt-cart-v1", cart);
      renderCart();
    }
    const quickButton = event.target.closest("[data-quick-order]");
    if (quickButton) {
      const product = products[quickButton.dataset.quickOrder];
      const modalElement = $("#quickOrderModal");
      if (product && modalElement && window.bootstrap) {
        $("#quickProduct").value = product.id;
        $("[data-quick-product-name]").textContent = product.name;
        bootstrap.Modal.getOrCreateInstance(modalElement).show();
      }
    }
  });

  window.addEventListener("storage", event => {
    if (event.key === "volt-cart-v1") {
      cart = readStorage("volt-cart-v1", {});
      renderCart();
    }
    if (event.key === "volt-favorites-v1") {
      favorites = readStorage("volt-favorites-v1", []).filter(id => products[id]);
      renderFavorites();
    }
  });

  async function loadProducts() {
    try {
      const response = await fetch("/api/products?limit=100");
      if (!response.ok) throw new Error("API unavailable");
      const data = await response.json();
      const loaded = Object.fromEntries(data.items.map(item => [item.id, item]));
      Object.keys(products).forEach(id => delete products[id]);
      Object.assign(products, loaded);
      cart = Object.fromEntries(Object.entries(cart).filter(([id]) => products[id]));
      favorites = favorites.filter(id => products[id]);
      comparison = comparison.filter(id => products[id]);
    } catch { /* Локальный каталог остаётся доступным без сервера. */ }
  }

  loadProducts().finally(() => {
    initNavigation();
    initForms();
    initCatalog();
    initProduct();
    initOrder();
    initMap();
    initCartPage();
    initCompare();
    renderCart();
    renderFavorites();
    renderCompareButtons();
    refreshCompare();
  });
})();
