(() => {
  "use strict";

  const $ = selector => document.querySelector(selector);
  const escapeHtml = value => String(value ?? "").replace(/[&<>'"]/g, char => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&#39;", '"': "&quot;" })[char]);
  const formatPrice = value => `${new Intl.NumberFormat("ru-RU").format(value)} ₽`;
  let editingId = null;

  async function request(url, options = {}) {
    const response = await fetch(url, options);
    const data = await response.json().catch(() => ({}));
    if (response.status === 401 && url !== "/api/admin/login") {
      showLogin();
      throw new Error("Требуется вход");
    }
    if (!response.ok) throw new Error(data.error || "Ошибка сервера");
    return data;
  }

  function showError(message) {
    const alert = $("#adminError");
    alert.textContent = message;
    alert.classList.remove("d-none");
    window.setTimeout(() => alert.classList.add("d-none"), 5000);
  }

  function showLogin() {
    $("#loginSection").classList.remove("d-none");
    $("#adminApp").classList.add("d-none");
    $("#logoutButton").classList.add("d-none");
  }

  function showApp() {
    $("#loginSection").classList.add("d-none");
    $("#adminApp").classList.remove("d-none");
    $("#logoutButton").classList.remove("d-none");
  }

  async function loadOrders() {
    const { items } = await request("/api/admin/orders");
    $("#ordersTable").innerHTML = items.map(order => {
      const products = order.items.map(item => `${escapeHtml(item.id)} × ${item.qty}`).join("<br>");
      const statuses = ["new", "confirmed", "shipped", "done", "cancelled"].map(status => `<option value="${status}"${status === order.status ? " selected" : ""}>${status}</option>`).join("");
      return `<tr><td>${escapeHtml(order.orderNumber)}</td><td>${escapeHtml(order.name)} ${escapeHtml(order.surname)}<br>${escapeHtml(order.phone)}<br>${escapeHtml(order.email)}</td><td>${products}</td><td>${formatPrice(order.total)}</td><td>${escapeHtml(order.payment)}</td><td><select class="form-select form-select-sm" data-order-status="${order.id}">${statuses}</select></td><td>${escapeHtml(order.createdAt)}</td></tr>`;
    }).join("") || '<tr><td colspan="7">Заказов пока нет</td></tr>';
  }

  async function loadQuickOrders() {
    const { items } = await request("/api/admin/quick-orders");
    $("#quickTable").innerHTML = items.map(item => `<tr><td>${escapeHtml(item.productId)}</td><td>${escapeHtml(item.name)}</td><td>${escapeHtml(item.phone)}</td><td>${escapeHtml(item.comment)}</td><td>${escapeHtml(item.createdAt)}</td></tr>`).join("") || '<tr><td colspan="5">Заявок пока нет</td></tr>';
  }

  async function loadFeedback() {
    const { items } = await request("/api/admin/feedback");
    $("#feedbackTable").innerHTML = items.map(item => `<tr><td>${escapeHtml(item.name)}</td><td>${escapeHtml(item.email)}</td><td>${escapeHtml(item.topic)}</td><td>${escapeHtml(item.message)}</td><td>${escapeHtml(item.createdAt)}</td></tr>`).join("") || '<tr><td colspan="5">Сообщений пока нет</td></tr>';
  }

  async function loadSubscribers() {
    const { items } = await request("/api/admin/subscribers");
    $("#subscribersList").innerHTML = items.map(item => `<li class="list-group-item">${escapeHtml(item.email)} · ${escapeHtml(item.createdAt)}</li>`).join("") || '<li class="list-group-item">Подписчиков пока нет</li>';
  }

  async function loadProducts() {
    const { items } = await request("/api/products?limit=100");
    $("#productsTable").innerHTML = items.map(product => `<tr><td>${escapeHtml(product.id)}</td><td>${escapeHtml(product.name)}</td><td>${escapeHtml(product.category)}</td><td>${formatPrice(product.price)}</td><td><button class="button button--outline button--sm" type="button" data-edit-product="${escapeHtml(product.id)}">Изменить</button> <button class="button button--dark button--sm" type="button" data-delete-product="${escapeHtml(product.id)}">Удалить</button></td></tr>`).join("");
    window.voltAdminProducts = Object.fromEntries(items.map(product => [product.id, product]));
  }

  function resetProductForm() {
    editingId = null;
    $("#productForm").reset();
    $("#productOriginalId").value = "";
    $("#productId").disabled = false;
    $("#productSubmit").textContent = "Добавить товар";
    $("#productCancel").classList.add("d-none");
  }

  function fillProductForm(product) {
    editingId = product.id;
    $("#productId").value = product.id;
    $("#productId").disabled = true;
    $("#productName").value = product.name;
    $("#productCategory").value = product.category;
    $("#productPrice").value = product.price;
    $("#productOldPrice").value = product.oldPrice || "";
    $("#productImage").value = product.image;
    $("#productRating").value = product.rating;
    $("#productReviews").value = product.reviews;
    $("#productBadge").value = product.badge;
    $("#productOptions").value = (product.options || []).join(", ");
    $("#productIsNew").checked = Boolean(product.isNew);
    $("#productAlt").value = product.alt;
    $("#productDescription").value = product.description;
    $("#productLongDescription").value = product.longDescription;
    $("#productSpecs").value = JSON.stringify(product.specs || {}, null, 2);
    $("#productSubmit").textContent = "Сохранить изменения";
    $("#productCancel").classList.remove("d-none");
    $("#productForm").scrollIntoView({ behavior: "smooth", block: "center" });
  }

  async function loadAll() {
    try {
      await Promise.all([loadOrders(), loadQuickOrders(), loadFeedback(), loadSubscribers(), loadProducts()]);
    } catch (error) {
      showError(error.message);
    }
  }

  $("#loginForm").addEventListener("submit", async event => {
    event.preventDefault();
    try {
      await request("/api/admin/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: $("#adminEmail").value, password: $("#adminPassword").value })
      });
      showApp();
      await loadAll();
    } catch (error) {
      showError(error.message);
    }
  });

  $("#logoutButton").addEventListener("click", async () => {
    await request("/api/admin/logout", { method: "POST" }).catch(() => {});
    showLogin();
  });

  $("#productForm").addEventListener("submit", async event => {
    event.preventDefault();
    let specs = {};
    try {
      specs = $("#productSpecs").value.trim() ? JSON.parse($("#productSpecs").value) : {};
    } catch {
      showError("Характеристики должны быть корректным JSON-объектом");
      return;
    }
    const oldPrice = Number($("#productOldPrice").value);
    const product = {
      id: $("#productId").value.trim(),
      name: $("#productName").value,
      category: $("#productCategory").value,
      price: Number($("#productPrice").value),
      oldPrice: oldPrice > 0 ? oldPrice : null,
      image: $("#productImage").value,
      rating: Number($("#productRating").value) || 0,
      reviews: Number($("#productReviews").value) || 0,
      badge: $("#productBadge").value,
      options: $("#productOptions").value.split(",").map(item => item.trim()).filter(Boolean),
      isNew: $("#productIsNew").checked,
      alt: $("#productAlt").value,
      description: $("#productDescription").value,
      longDescription: $("#productLongDescription").value,
      specs
    };
    try {
      await request(editingId ? `/api/admin/products/${editingId}` : "/api/admin/products", {
        method: editingId ? "PUT" : "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(product)
      });
      resetProductForm();
      await loadProducts();
    } catch (error) {
      showError(error.message);
    }
  });

  $("#productCancel").addEventListener("click", resetProductForm);

  document.addEventListener("click", async event => {
    const editButton = event.target.closest("[data-edit-product]");
    if (editButton) {
      fillProductForm(window.voltAdminProducts[editButton.dataset.editProduct]);
      return;
    }
    const deleteButton = event.target.closest("[data-delete-product]");
    if (deleteButton && window.confirm("Удалить товар?")) {
      try {
        await request(`/api/admin/products/${deleteButton.dataset.deleteProduct}`, { method: "DELETE" });
        await loadProducts();
      } catch (error) {
        showError(error.message);
      }
    }
  });

  document.addEventListener("change", async event => {
    const select = event.target.closest("[data-order-status]");
    if (!select) return;
    try {
      await request(`/api/admin/orders/${select.dataset.orderStatus}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ status: select.value })
      });
    } catch (error) {
      showError(error.message);
    }
  });

  request("/api/admin/session").then(async () => {
    showApp();
    await loadAll();
  }).catch(showLogin);
})();
