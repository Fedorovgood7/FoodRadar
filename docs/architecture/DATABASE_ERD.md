# PostgreSQL · логические связи

~~~mermaid
erDiagram
 users ||--o{ sessions : owns
 users ||--o{ user_equipment : selects
 equipment_catalog ||--o{ user_equipment : device
 users ||--o{ pantry_lots : stores
 ingredients ||--o{ pantry_lots : identifies
 catalog_products o|--o{ pantry_lots : describes
 catalog_products ||--o{ product_barcodes : has
 catalog_products ||--o{ product_nutrition : versions
 ingredients ||--o{ ingredient_aliases : names
 ingredients ||--o{ recipe_ingredients : used
 recipes ||--|{ recipe_ingredients : needs
 recipes ||--|{ recipe_steps : orders
 recipes ||--o{ recipe_equipment : groups
 equipment_catalog ||--o{ recipe_equipment : device
 recipes ||--|{ recipe_sources : credits
 recipes ||--o{ recipe_nutrition : portions
 users ||--o{ shopping_lists : owns
 shopping_lists ||--o{ shopping_list_items : contains
 users ||--o{ shopping_suggestions : receives
 shopping_suggestions o|--o| shopping_list_items : promoted
 users ||--o{ nutrition_days : tracks
 nutrition_days ||--o{ nutrition_entries : contains
 users ||--o{ nutrition_goals : sets
~~~

| Таблица | Ключевые поля и ограничения |
|---|---|
| users | id UUID, timezone, equipment_checked_at nullable |
| pantry_lots | id, user_id, ingredient_id, product_id?, precision exact/approx/unknown, quantity numeric, unit_id, expires_on date?, opened_at?, finished_at?, version. Для unknown количество NULL, иначе положительное. Индекс активных по владельцу, ингредиенту и дате |
| pantry_thresholds | уникальная пара пользователь + ингредиент, минимум и единица. При неподтверждённом дефиците запросить уточнение |
| units, unit_conversions | размерность, коэффициент, ингредиент для особых преобразований, источник |
| product_barcodes | code text, формат, поставщик, внешний ID. Индекс по коду. Конфликт источников требует сверки |
| recipes | id версии, slug, порции > 0, статус. Одна опубликованная версия на slug. Шаги уникальны по версии и номеру |
| recipe_ingredients | количество > 0, единица, роль. Вес выводится из роли. Замены связаны со строкой рецепта |
| recipe_equipment | версия, группа, устройство, вариант шагов. Обязательность задаётся на уровне группы |
| shopping_suggestions | владелец, причина, ингредиент, рецепт?, статус. Уникальный suggestion_id в строках списка при переносе |
| nutrition_days | unique(user_id, local_date) |
| nutrition_entries | day_id, eaten_at timestamptz, timezone, название, источник, база расчёта, количество, снимок БЖУ и ккал numeric nullable по каждому полю |
| nutrition_goals | unique(user_id, effective_from), положительные цели, ккал nullable. Выбирать последнюю дату ≤ дню отчёта |

Связи избранного уникальны по пользователю и рецепту. Для ручного товара хранить владельца. Публичный каталог не пополняется автоматически.
