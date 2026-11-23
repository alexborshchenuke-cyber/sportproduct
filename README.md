# VOLT — интернет-магазин спортивных товаров

Многостраничный frontend-магазин с неоновой дизайн-системой, реальными фотографиями товаров и интерактивной Яндекс Картой.

## Страницы

- `index.html` — главная, популярные товары и шесть FAQ в две колонки;
- `catalog.html` — каталог с липким поиском, фильтрами и сортировкой;
- `product.html` — товар, характеристики и компактные отзывы;
- `cart.html` — отдельная корзина с изменением количества;
- `compare.html` — сравнение до трёх товаров одной категории;
- `order.html` — оформление заказа;
- `about.html` — история и философия бренда в двух крупных разделах;
- `contacts.html` — магазины, Яндекс Карта, анимированная композиция и обратная связь.

## Возможности

- каталог из 10 товаров с поиском, сортировкой и фильтрами;
- фильтры по категории, цене, скидкам, новинкам и избранному;
- открытие любого товара через `product.html?id=...`;
- корзина, избранное и список сравнения в `localStorage`;
- выбор варианта товара и изменение количества;
- сравнение цены, рейтинга, вариантов и характеристик;
- оформление заказа, самовывоз или доставка, промокод `START15`;
- формы с HTML/JavaScript-валидацией;
- локальные реальные фотографии товаров;
- официальный iframe-виджет Яндекс Карт с тремя метками;
- светлая и тёмная темы с кнопкой переключения и сохранением выбора;
- адаптивная навигация, таблицы, формы и изображения;
- клавиатурная навигация, видимый фокус и `prefers-reduced-motion`.

Данные корзины, избранного, сравнения, заявок и выбранной темы хранятся в браузере. Серверная оплата не подключена.

## Структура

```text
*.html                  страницы магазина
css/
  style.css             переменные, базовые стили и БЭМ-компоненты
  custom.css            Bootstrap и компоненты страниц
  responsive.css        адаптивные правила
  theme.css             светлая тема и иконки переключателя
js/
  products.js           данные каталога
  main.js               интерактивные сценарии
  theme.js              выбор и сохранение темы
assets/
  favicon.jpg
  images/               локальные фотографии товаров
  images/photo-credits.json
vendor/
  bootstrap.min.css
  bootstrap.bundle.min.js
```

## Запуск через виртуальное окружение

Сайт состоит из статических HTML-файлов, поэтому сервер нужен только для корректной работы путей и `localStorage`. Все шаги выполняются в терминале внутри папки проекта.

### 1. Убедитесь, что установлен Python

```bash
python --version
```

Должна выйти версия 3.10 или новее. Если Python не найден, скачайте его с [python.org](https://www.python.org/downloads/).

### 2. Создайте виртуальное окружение (один раз)

```bash
python -m venv .venv
```

> Если папка `.venv` уже есть, этот шаг можно пропустить.

### 3. Активируйте окружение

**Git Bash:**

```bash
source .venv/Scripts/activate
```

**PowerShell:**

```powershell
.venv\Scripts\Activate.ps1
```

Если PowerShell показывает ошибку политики выполнения, разрешите скрипты для текущего пользователя:

```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```

**Командная строка Windows (cmd):**

```cmd
.venv\Scripts\activate.bat
```

После активации в начале строки появится префикс `(.venv)`.

### 4. Запустите локальный сервер

```bash
python -m http.server 8000 --bind 127.0.0.1
```

Сервер будет доступен по адресу:

```text
http://localhost:8000
```

Откройте эту ссылку в браузере.

### 5. Остановка сервера и выход из окружения

Чтобы остановить сервер, нажмите `Ctrl + C` в терминале. Чтобы выйти из виртуального окружения, выполните:

```bash
deactivate
```

### Что работает локально, а что требует интернет

- HTML, CSS, Bootstrap, JavaScript и фотографии товаров загружаются локально.
- Яндекс Карта на странице контактов подгружается из интернета, поэтому без сети она не отобразится.

## Проверка

В Google Chrome проверены поиск, фильтры, корзина, сравнение, формы, оформление заказа и загрузка Яндекс Карты. Все страницы проверяются на ширинах 360, 430, 768, 1024 и 1440 px.

## Источники фотографий

Фотографии получены из Wikimedia Commons и приведены к единому размеру карточек. Полные сведения находятся в `assets/images/photo-credits.json`.

- **shoe-volt.jpg:** Aw1805, «On Cloud Running Shoes», CC BY-SA 4.0 — [источник](https://commons.wikimedia.org/wiki/File:On_Cloud_Running_Shoes.jpg).
- **shoe-air.jpg:** Hjfm 003, «Nike Vaporfly Next sneakers», CC BY-SA 4.0 — [источник](https://commons.wikimedia.org/wiki/File:HK_clothing_NIKE_brand_Vaporfly_Next_sneakers_white_n_silver_shoes_October_2022_Px3_03.jpg).
- **shoe-run.jpg:** Jjanhone, «Salomon trail running shoes women Speedcross», CC BY-SA 4.0 — [источник](https://commons.wikimedia.org/wiki/File:Salomon_trail_running_shoes_women_Speedcross.jpg).
- **watch.jpg:** Melyanac, «Garmin Forerunner 55», CC0 — [источник](https://commons.wikimedia.org/wiki/File:Garmin_Forerunner_55.jpg).
- **bike.jpg:** Andrej Shadura, «Azor Oma Oklahoma R3D Violet Matt», CC BY 4.0 — [источник](https://commons.wikimedia.org/wiki/File:Azor_Oma_Oklahoma_R3D_Violet_Matt.jpg).
- **backpack.jpg:** Alexto Production, «Backpack», CC BY 4.0 — [источник](https://commons.wikimedia.org/wiki/File:Backpack_(AM_2014.66.1-1).jpg).
- **training.jpg:** Sterling, «Gym Dumbbells For Working Out», CC BY 3.0 — [источник](https://commons.wikimedia.org/wiki/File:Gym_Dumbbells_For_Working_Out_(193383405).jpeg).
- **yoga.jpg:** Femivaco, «Yoga mat and water bottle in a living room», CC BY 4.0 — [источник](https://commons.wikimedia.org/wiki/File:Yoga_mat_and_water_bottle_in_a_living_room.jpg).
- **basketball.jpg:** MrX, «Isolated basketball», CC BY-SA 3.0 — [источник](https://commons.wikimedia.org/wiki/File:Isolated_basketball.png).
- **tennis.jpg:** Vladsinger, «Tennis Racket and Balls», CC BY-SA 3.0 — [источник](https://commons.wikimedia.org/wiki/File:Tennis_Racket_and_Balls.jpg).
