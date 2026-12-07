package main

import "strings"

type Product struct {
	ID              string            `json:"id"`
	Alt             string            `json:"alt"`
	Name            string            `json:"name"`
	Category        string            `json:"category"`
	Price           int               `json:"price"`
	OldPrice        *int              `json:"oldPrice"`
	Image           string            `json:"image"`
	Badge           string            `json:"badge"`
	Rating          float64           `json:"rating"`
	Reviews         int               `json:"reviews"`
	Description     string            `json:"description"`
	LongDescription string            `json:"longDescription"`
	Options         []string          `json:"options"`
	Specs           map[string]string `json:"specs"`
	IsNew           bool              `json:"isNew"`
}

type productDetails struct {
	Alt             string            `json:"alt"`
	Badge           string            `json:"badge"`
	Rating          float64           `json:"rating"`
	Reviews         int               `json:"reviews"`
	LongDescription string            `json:"longDescription"`
	Options         []string          `json:"options"`
	Specs           map[string]string `json:"specs"`
}

func intPtr(value int) *int { return &value }

func categoryKey(category string) string {
	switch {
	case strings.Contains(category, "Кроссовки"):
		return "shoes"
	case strings.Contains(category, "Тренировки"):
		return "training"
	case strings.Contains(category, "Outdoor"):
		return "outdoor"
	case strings.Contains(category, "Игры"):
		return "games"
	default:
		return "gadgets"
	}
}

var seedProducts = []Product{
	{ID: "volt-flux", Alt: "Чёрные беговые кроссовки VOLT Flux 01 с белой амортизирующей подошвой", Name: "VOLT Flux 01", Category: "Бег / Кроссовки", Price: 12990, OldPrice: intPtr(15990), Image: "assets/images/shoe-volt.jpg", Badge: "Хит продаж", Rating: 4.9, Reviews: 128,
		Description:     "Лёгкие беговые кроссовки для ежедневных тренировок. Пена Energy Foam возвращает энергию шага, а дышащий верх сохраняет комфорт на длинных дистанциях.",
		LongDescription: "Flux 01 создан для бегунов, которые ценят универсальность. Мягкая пена гасит ударную нагрузку, гибкие канавки помогают стопе двигаться естественно, а усиленные зоны подошвы отвечают за сцепление на мокром асфальте.",
		Options:         []string{"38", "39", "40", "41", "42", "43", "44"},
		Specs:           map[string]string{"Назначение": "Бег по асфальту", "Материал верха": "Инженерная сетка AirMesh", "Подошва": "Energy Foam / резина GripX", "Перепад высоты": "8 мм", "Вес": "245 г (размер 42)", "Гарантия": "12 месяцев"}},
	{ID: "aero-city", Alt: "Белые городские кроссовки VOLT Aero City с массивной подошвой", Name: "VOLT Aero City", Category: "Город / Кроссовки", Price: 10490, Image: "assets/images/shoe-air.jpg", Badge: "Городская серия", Rating: 4.8, Reviews: 91,
		Description:     "Универсальные кроссовки для города и активных прогулок. Мягкая стелька, дышащие панели и износостойкая подошва для долгого дня на ногах.",
		LongDescription: "Aero City сочетает спортивную конструкцию и сдержанный городской дизайн. Анатомическая стелька поддерживает свод стопы, а облегчённая подошва подходит для ежедневных маршрутов.",
		Options:         []string{"38", "39", "40", "41", "42", "43", "44"},
		Specs:           map[string]string{"Назначение": "Город и ходьба", "Материал верха": "Текстиль / эко-кожа", "Подошва": "EVA / резина CityGrip", "Перепад высоты": "10 мм", "Вес": "280 г (размер 42)", "Гарантия": "12 месяцев"}},
	{ID: "trail-peak", Alt: "Трейловые кроссовки VOLT Trail Peak в белом, мятном и чёрном цветах", Name: "VOLT Trail Peak", Category: "Трейл / Кроссовки", Price: 14590, Image: "assets/images/shoe-run.jpg", Badge: "Трейл", Rating: 4.7, Reviews: 64,
		Description:     "Уверенное сцепление на грунте, камнях и после дождя. Усиленный мысок защищает стопу, а цепкий протектор помогает держать темп на пересечённой местности.",
		LongDescription: "Trail Peak рассчитан на природные маршруты и переменчивую погоду. Глубокий протектор, защитная накладка и стабильная платформа дают контроль на подъёмах и спусках.",
		Options:         []string{"39", "40", "41", "42", "43", "44", "45"},
		Specs:           map[string]string{"Назначение": "Трейлраннинг", "Материал верха": "Плотная сетка TrailShield", "Подошва": "Резина WildGrip, шипы 5 мм", "Перепад высоты": "6 мм", "Вес": "295 г (размер 42)", "Гарантия": "12 месяцев"}},
	{ID: "pulse-watch", Alt: "Спортивные часы VOLT Pulse S2 с чёрным силиконовым ремешком", Name: "VOLT Pulse S2", Category: "Гаджеты / Часы", Price: 18490, Image: "assets/images/watch.jpg", Badge: "Новинка", Rating: 4.8, Reviews: 86, IsNew: true,
		Description:     "Спортивные часы с пульсометром, GPS и 25 режимами тренировок. Анализируют сон и восстановление, работают до 14 дней без подзарядки.",
		LongDescription: "Pulse S2 помогает видеть не только результат, но и процесс. Часы записывают маршрут, оценивают нагрузку и синхронизируются с приложением VOLT Training.",
		Options:         []string{"Универсальный"},
		Specs:           map[string]string{"Дисплей": "AMOLED, 1,43 дюйма", "Датчики": "Пульс, SpO₂, GPS, компас", "Автономность": "До 14 дней", "Влагозащита": "5 ATM", "Ремешок": "Силикон, 22 мм", "Гарантия": "24 месяца"}},
	{ID: "vector-bike", Alt: "Городской велосипед VOLT Vector Ride с бордовой рамой и багажником", Name: "VOLT Vector Ride", Category: "Outdoor / Велосипеды", Price: 29990, OldPrice: intPtr(34990), Image: "assets/images/bike.jpg", Badge: "Городская серия", Rating: 4.9, Reviews: 47,
		Description:     "Лёгкий городской велосипед с алюминиевой рамой и семью скоростями. Для ежедневных поездок, длинных маршрутов и новых привычек.",
		LongDescription: "Vector Ride построен вокруг комфортной посадки и простого обслуживания. Алюминиевая рама, дисковые тормоза и универсальные покрышки уверенно работают в городе и на парковых дорожках.",
		Options:         []string{"17″", "19″", "21″"},
		Specs:           map[string]string{"Рама": "Алюминий 6061", "Скорости": "7", "Тормоза": "Механические дисковые", "Колёса": "28 дюймов", "Вес": "12,8 кг", "Гарантия": "24 месяца"}},
	{ID: "orbit-pack", Alt: "Оливковый рюкзак VOLT Orbit 24 с регулируемыми лямками и карманами", Name: "VOLT Orbit 24", Category: "Outdoor / Рюкзаки", Price: 6490, Image: "assets/images/backpack.jpg", Badge: "24 литра", Rating: 4.6, Reviews: 52,
		Description:     "Городской рюкзак с отделением для ноутбука и влагоотводящей спинкой. Продуманные карманы держат порядок даже в плотном графике.",
		LongDescription: "Orbit 24 подходит для тренировки, работы и короткого путешествия. Водоотталкивающая ткань защищает содержимое, а мягкие лямки равномерно распределяют нагрузку.",
		Options:         []string{"24 л"},
		Specs:           map[string]string{"Объём": "24 л", "Материал": "Полиэстер 900D", "Ноутбук": "До 16 дюймов", "Карманы": "7", "Вес": "780 г", "Гарантия": "12 месяцев"}},
	{ID: "force-dumbbell", Alt: "Разборные гантели VOLT Force 12 на стойке в тренажёрном зале", Name: "VOLT Force 12", Category: "Тренировки / Силовые", Price: 4990, Image: "assets/images/training.jpg", Badge: "Разборная", Rating: 4.8, Reviews: 39,
		Description:     "Разборная гантель с регулировкой веса и нескользящей рукояткой. Компактный инструмент для силовых тренировок дома.",
		LongDescription: "Force 12 позволяет менять нагрузку без набора отдельных гантелей. Надёжные фиксаторы удерживают диски, а рифлёная рукоятка даёт уверенный хват.",
		Options:         []string{"12 кг"},
		Specs:           map[string]string{"Максимальный вес": "12 кг", "Диски": "4 × 2 кг, 4 × 1 кг", "Рукоятка": "Сталь, неопрен", "Фиксаторы": "2 резьбовых замка", "Длина": "42 см", "Гарантия": "18 месяцев"}},
	{ID: "flow-mat", Alt: "Тёмный коврик для йоги VOLT Flow Pro на деревянном полу", Name: "VOLT Flow Pro", Category: "Тренировки / Йога", Price: 3290, Image: "assets/images/yoga.jpg", Badge: "Новинка", Rating: 4.9, Reviews: 73, IsNew: true,
		Description:     "Нескользящий коврик для йоги, мобилити и восстановления. Амортизирует суставы и сохраняет устойчивость в сложных положениях.",
		LongDescription: "Flow Pro сочетает мягкую поддержку и стабильную поверхность. Разметка помогает выстраивать положение тела, а ремень для переноски уже включён в комплект.",
		Options:         []string{"183 × 66 см"},
		Specs:           map[string]string{"Размер": "183 × 66 см", "Толщина": "6 мм", "Материал": "TPE, без ПВХ", "Поверхность": "Двухслойная, нескользящая", "Вес": "920 г", "Гарантия": "12 месяцев"}},
	{ID: "street-ball", Alt: "Оранжевый баскетбольный мяч VOLT Street Game с чёрными каналами", Name: "VOLT Street Game", Category: "Игры / Баскетбол", Price: 3990, Image: "assets/images/basketball.jpg", Badge: "Outdoor", Rating: 4.7, Reviews: 45,
		Description:     "Баскетбольный мяч для уличных площадок. Глубокие каналы и цепкое покрытие помогают контролировать мяч в быстрой игре.",
		LongDescription: "Street Game рассчитан на асфальт и резиновое покрытие. Износостойкий композит сохраняет текстуру, а бутиловая камера долго удерживает давление.",
		Options:         []string{"Размер 7", "Размер 6"},
		Specs:           map[string]string{"Тип": "Баскетбольный", "Покрытие": "Износостойкий композит", "Камера": "Бутиловая", "Давление": "0,56–0,62 бар", "Назначение": "Улица / зал", "Гарантия": "6 месяцев"}},
	{ID: "smash-racket", Alt: "Теннисная ракетка VOLT Smash Control с мячами на корте", Name: "VOLT Smash Control", Category: "Игры / Теннис", Price: 8990, Image: "assets/images/tennis.jpg", Badge: "Control", Rating: 4.6, Reviews: 28,
		Description:     "Манёвренная теннисная ракетка для контроля и стабильных ударов. Подходит начинающим и продолжающим игрокам.",
		LongDescription: "Smash Control помогает уверенно направлять мяч и прогрессировать в технике. Графитовый композит снижает вибрацию, а увеличенное игровое пятно прощает неточные удары.",
		Options:         []string{"L2", "L3"},
		Specs:           map[string]string{"Материал": "Графитовый композит", "Площадь головы": "100 in²", "Вес": "285 г", "Баланс": "330 мм", "Струнная формула": "16 × 19", "Гарантия": "12 месяцев"}},
}
