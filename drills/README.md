# Go-дриллы

Короткие упражнения на «память рук». Цель не решить задачу, а написать её с пустого файла без подсказок.

## Правила

- Пустой файл, таймер, документацию не открываешь. Застрял — пишешь `// TODO` и идёшь дальше.
- В GoLand на время дрилла выключены Full Line completion и AI-подсказки. Обычное автодополнение имён можно.
- Каждый дрилл делаешь **3 раза** в разные дни. Повтор — в той же папке с нуля: удаляешь код и пишешь заново.
- После первого прохода присылаешь код на ревью вместе со временем по частям.
- Перед коммитом: `go fmt ./...`, `go vet ./...`, `go test ./drills/...`.

## Структура

```
drills/
  README.md
  01-listings/
    listings.go
    listings_test.go
  02-.../
```

Каждый дрилл — отдельный пакет. Имя пакета без цифр и дефисов: папка `01-listings`, внутри `package listings`.

## Журнал

| № | Дрилл | Проход 1 | Проход 2 | Проход 3 |
|---|---|---|---|---|
| 01 | listings | 27.11 ✅ с ревью | | |
| 02 | bookings | 28.11 ✅ с ревью | | |
| 03 | errors | | | |
| 04 | interfaces | | | |
| 05 | json | | | |
| 06 | stack | | | |
| 07 | goroutines | | | |
| 08 | context | | | |
| 09 | http | | | |
| 10 | cache | | | |

В ячейку пиши время, например `18 мин`.

### Заметки по проходам

**01 listings, проход 1 (27.11):** спотыкался на —
1. `type` vs `var` для структуры
2. `[]int` vs `[]string` в таблице теста (Ruby прощает `"100"`/`100`)
3. функция даёт два значения — `got, err :=`, а не `got :=`
4. пустой слайс ≠ ошибка (`[]string{}` → `nil`, а не `err`)
5. индекс в ошибке: `idx` из `range`, не распарсенное число
6. `errors.As` ставить в ветку `if tc.wantErr`, не после `err != nil`

На проходе 2 эти шесть — цель. Соло, без ревью, на время.

**02 bookings, проход 1 (28.11):** спотыкался на —
1. даты сравнивают через `time.Compare`/`Before`, не через перевод в число
2. `slices.Sort*` мутирует на месте — оригинал защищай `slices.Clone`
3. `ID` vs `UnitID` — два `int`, заполнил не то поле, нулевое `0` молчит
4. граница интервала: `<` полуоткрытый `[in, out)` vs `<=` закрытый
5. `OverLaps(a, b)` — два аргумента, не обёртка `Params{}`; тип у вложенной структуры в таблице обязателен (`input: Params{...}`)
6. имя кейса должно совпадать с тем, что он реально проверяет (`touching_edges` с неравными часами; `original not mutated` без проверки входа)

На проходе 2 эти шесть — цель. Соло, без ревью, на время.

---

## 01. listings — слайсы и map (20 мин)

Ruby-аналог:

```ruby
listings.select { |l| l.price <= budget }.group_by(&:city).transform_values(&:count)
```

- **A (5 мин).** Структура `Listing{ID int, City string, Price int}`. `FilterByBudget(listings []Listing, budget int) []Listing`.
- **B (5 мин).** `CountByCity(listings []Listing) map[string]int`.
- **C (10 мин).** `ParsePrices(raw []string) ([]int, error)` через `strconv.Atoi`. Ошибка обёрнута через `%w` и содержит индекс: `price at index 2: ...`.
- **Бонус.** Table-driven тест для `ParsePrices`: всё валидно, пустой слайс, мусор в середине.

## 02. bookings — сортировка и поиск (20 мин)

Ruby-аналог: `bookings.sort_by(&:move_in)`, `bookings.find { |b| b.id == id }`, `bookings.any? { ... }`.

- **A.** Структура `Booking{ID int, UnitID int, MoveIn, MoveOut time.Time}`. `SortByMoveIn(b []Booking)` через `slices.SortFunc` или `sort.Slice`.
- **B.** `FindByID(b []Booking, id int) (Booking, bool)`.
- **C.** `Overlaps(a, b Booking) bool` — пересечение полуинтервалов `[MoveIn, MoveOut)`.
- **D.** `HasConflict(existing []Booking, candidate Booking) bool` — есть ли пересечение с бронью того же `UnitID`.

## 03. errors — свои ошибки (15 мин)

Ruby-аналог: `class NotFound < StandardError`, `rescue NotFound`.

- **A.** Sentinel-ошибка `ErrNotFound` через `errors.New`.
- **B.** Тип `ValidationError{Field, Reason string}` с методом `Error() string`.
- **C.** `GetUnit(id int) (Unit, error)`: для `id <= 0` возвращает `ValidationError`, для неизвестного id — обёрнутую `ErrNotFound`.
- **D.** Тест: `errors.Is` для not found и `errors.As` для валидации.

## 04. interfaces — duck typing по-Go (15 мин)

Ruby-аналог: любой объект с методом `#notify`.

- **A.** Интерфейс `Notifier{ Notify(to, msg string) error }`.
- **B.** Две реализации: `EmailNotifier` и `FakeNotifier`, который сохраняет сообщения в слайс.
- **C.** `NotifyAll(n Notifier, recipients []string, msg string) error` — продолжает рассылку при ошибке и возвращает все ошибки через `errors.Join`.
- **D.** Тест на `FakeNotifier`.

## 05. json — сериализация (15 мин)

Ruby-аналог: `as_json(only: ...)`, `JSON.parse`.

- **A.** Структура `Listing` с тегами: `id`, `city`, `price_cents`, поле `Description` с `omitempty`, поле `internalNote` не попадает в JSON.
- **B.** `Encode(l []Listing) ([]byte, error)` и `Decode(data []byte) ([]Listing, error)`.
- **C.** Тест: encode → decode даёт тот же слайс (`reflect.DeepEqual` или `slices.Equal` с компаратором).

## 06. stack — методы и указатели (15 мин)

- **A.** Тип `Stack` поверх `[]int`: `Push`, `Pop() (int, bool)`, `Peek() (int, bool)`, `Len() int`.
- **B.** Объясни в комментарии, почему ресиверы `Push` и `Pop` должны быть указателями.
- **C.** Сделай `Stack[T any]` на дженериках.

## 07. goroutines — fan-out / fan-in (20 мин)

Ruby-аналог: `Parallel.map` или пул Sidekiq-воркеров.

- **A.** `SquareAll(nums []int) []int` — каждый элемент считается в своей горутине, порядок результата сохраняется. `sync.WaitGroup`, без мьютекса.
- **B.** То же через канал результатов: каждая горутина шлёт `{index, value}`.
- **C.** Тест с `go test -race`.

## 08. context — отмена и таймаут (20 мин)

- **A.** `SlowFetch(ctx context.Context, id int) (string, error)` — «работает» 200 мс через `time.After`, но возвращает `ctx.Err()`, если контекст отменили раньше.
- **B.** Тест: с `context.WithTimeout` на 50 мс получаем `context.DeadlineExceeded` (проверка через `errors.Is`).
- **C.** Тест: с таймаутом 1 с получаем результат.

## 09. http — хендлер без фреймворка (20 мин)

Ruby-аналог: `render json: @listing, status: :ok`.

- **A.** `GET /listings/{id}` на `http.ServeMux` с паттернами Go 1.22+ и `r.PathValue("id")`.
- **B.** Невалидный id → 400, неизвестный → 404, найденный → 200 с JSON и `Content-Type: application/json`.
- **C.** Тест через `httptest.NewRecorder` на все три кейса.

## 10. cache — конкурентно-безопасная map (20 мин)

Ruby-аналог: `Rails.cache.fetch(key, expires_in:)`.

- **A.** `Cache` с `Get(key string) (string, bool)` и `Set(key, value string, ttl time.Duration)` на `sync.RWMutex`.
- **B.** Протухшие записи не возвращаются.
- **C.** Тест с горутинами под `-race`.
- **Бонус.** Время передаётся через поле `now func() time.Time`, чтобы в тесте не ждать реальный TTL.
