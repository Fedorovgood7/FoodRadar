# REST /api/v1 · проект контракта

Черновик для последующей формализации в OpenAPI. JSON, ID строковые, даты YYYY-MM-DD. Гостю доступны вход, регистрация, справочники, публичные рецепты и подбор по временному набору. Остальное требует сессии. Владелец определяется сервером.

| Метод и путь | Данные и результат |
|---|---|
| POST /auth/register, /auth/login, /auth/logout | email и пароль для первых двух, выход завершает сессию |
| GET, DELETE /me · PATCH /me/preferences | профиль, удаление, изменение timezone |
| GET /ingredients?query=… · GET /ingredients/categories | варианты с id, именем и единицами |
| GET /equipment · GET, PUT /me/equipment | справочник, checked и ids |
| GET /me/pantry · GET /me/pantry/alerts | партии и локальные статусы дат |
| POST /me/pantry/lots · PATCH, DELETE /me/pantry/lots/{id} | партия как в примере ниже, версия для изменения |
| GET /products/barcode/{code} · POST /me/pantry/from-product | кандидаты с источником → подтверждённый product_id и поля партии |
| GET /recipes · GET /recipes/{id} | список с cursor и slug, полная версия со steps и nutrition |
| GET /me/favorites · POST, DELETE /me/favorites/{recipeId} | избранное |
| GET, POST /me/shopping-lists · PATCH, DELETE /me/shopping-lists/{id} | список, создание и управление по имени |
| POST /me/shopping-lists/{id}/items · PATCH, DELETE /me/shopping-lists/{id}/items/{itemId} | ingredient_id, quantity, unit, checked |
| GET /me/shopping-suggestions · POST /me/shopping-suggestions/{id}/promote | причина и дефицит → передать list_id, повтор возвращает прежний item_id |
| POST /me/nutrition/entries · PATCH, DELETE /me/nutrition/entries/{id} | kind recipe/product/manual, source_id либо ручные значения, amount, unit, eaten_at |
| PUT /me/nutrition/goals | effective_from, protein_g, fat_g, carbs_g, kcal? |
| GET /me/nutrition/day?date=… · GET /me/nutrition/history?from=…&to=… | записи дня или дни периода включительно, суммы и прогресс |

Для каждого показателя возвращать known_sum, complete, goal, remaining, excess. Если нет известных значений, сумма null. При неполных данных скрыть остаток и превышение. В истории различать дни без записей и нулевые значения.

## POST /recipes/match

Варианты входа — temporary с партиями и техникой либо pantry с сессией. Количество порций положительное. Пример гостевого запроса и фрагмент ответа для одного блюда.

~~~json
{"mode":"temporary","servings":2,"equipment":{"checked":true,"ids":["stove"]},"lots":[{"ingredient_id":"egg","precision":"exact","quantity":4,"unit":"pcs"},{"ingredient_id":"milk","precision":"exact","quantity":100,"unit":"ml"},{"ingredient_id":"milk","precision":"unknown","quantity":null,"unit":"ml"}]}
~~~
~~~json
{"items":[{"id":"omelet","group":"check_quantity","score":null,"equipment":"ok","reasons":[{"ingredient_id":"milk","required":200,"confirmed":100,"unit":"ml","missing":null,"code":"unknown_quantity"}]}]}
~~~

Успех 200, создание 201, удаление 204. Ошибки вида {"code":"invalid_quantity","field":"quantity"}. 401 без сессии, 404 отсутствует или чужой объект, 409 устаревшая версия, 422 неверные поля, 429 лимит, 503 каталог недоступен. Пустой результат поиска товара — 200 с пустым массивом.

## Реализовано в миграции 000002

Браузер обращается к /api/v1 через Next.js. Для записи передавать X-FoodRadar со значением 1, тело JSON. Сессия fr_session устанавливается сервером. Успешные операции изменения возвращают 204. GET /me возвращает email, name и timezone. Регистрация требует эти поля и password. PATCH /me/preferences принимает name и timezone.

GET /me/pantry возвращает массив партий с days относительно локального дня пользователя. POST /me/pantry/lots принимает ingredient (ID из каталога), quantity (число или null), approximate (boolean) и expires (YYYY-MM-DD или null). Единица задаётся каталогом. PATCH /me/pantry/lots/{id} заменяет сразу все три изменяемых поля, ингредиент неизменяем. DELETE по тому же адресу удаляет одну партию. Контроль конкурентных изменений по версии ещё не реализован.

## Рецепты и личные продукты · 000003

GET /equipment возвращает доступные названия. PUT /me/equipment принимает equipment (массив строк). GET /me включает equipment, null означает отсутствие настройки.

POST /me/pantry/lots дополнительно принимает custom (личное название), unit (г, мл или шт.) и ingredient (0 без связи или идентификатор с той же единицей).

GET /recipes и GET /recipes/{id} отдают исходные карточки. POST /recipes/match принимает снимок lots из GET /me/pantry, equipment, servings от 1 до 12 и необязательный cream для омлета. Гости передают canonical и unit без количества. Результат — массив карточек со статусом Group, пояснениями Parts[].Note, ToolNote, Soon и Score. Расчёт не меняет кладовую.

## Миграция 000004

Все операции требуют сессии. При изменении передавайте X-FoodRadar со значением 1. Успех записи — 204.

- GET /me/shopping-lists возвращает lists с items и minimums. POST с name создаёт список. PATCH и DELETE /me/shopping-lists/{id} меняют и удаляют его.
- POST /me/shopping-lists/{id}/items принимает name, amount и необязательный ключ suggestion, уникальный внутри списка. PATCH /me/shopping-items/{id} принимает name, amount, checked. DELETE удаляет позицию.
- PUT /me/minimums принимает ingredient и quantity. Ноль отключает порог. Рекомендации рассчитываются в клиенте из остатков, порогов и результата /recipes/match.
- GET /me/nutrition/entries?from=YYYY-MM-DD&to=YYYY-MM-DD возвращает entries и версии goals вплоть до конца периода. POST и PATCH с суффиксом /{id} для изменения принимают day, name, source, quantity, unit и nutrients (ккал, Б, Ж, У, допускается null для отдельных значений). DELETE /me/nutrition/entries/{id} удаляет запись.
- PUT /me/nutrition/goals принимает day и nutrients. БЖУ обязательны. Суммы и прогресс вычисляет клиент.
- GET /products/barcode/{code} возвращает code, name, brand, basis и nutrients. 422 — неверный код, 404 — нет товара, 503 — нет связи с каталогом.

## Почта · миграция 000006

POST /auth/register создаёт неподтверждённый аккаунт и отправляет письмо. Ответ 204 не открывает сессию. POST /auth/login до подтверждения при правильном пароле возвращает 403. GET /me включает verified_at.

- POST /auth/resend и /auth/forgot принимают email. Ответ 204 одинаков для существующего и отсутствующего аккаунта. В очереди до восьми параллельных отправок, без гарантии повторной доставки после остановки сервиса.
- POST /auth/verify принимает token из фрагмента #verify=. Срок 24 часа.
- POST /auth/reset принимает token из #reset= и password (не менее 10 символов, до 512 байтов). Срок 30 минут. Завершает все сессии и подтверждает владение адресом.
- При успехе 204, при недействительном или использованном токене 422. Повторный выпуск одного типа ссылки доступен через минуту и заменяет прежний токен. Токены в таблице email_tokens хранятся как SHA-256. Для всех POST нужен заголовок X-FoodRadar со значением 1.
