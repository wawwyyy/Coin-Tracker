# Структура MySQL

Файл schema.sql содержит схему двух таблиц CoinTracker с полями подтверждения Telegram. Счётчик следующей записи удалён. Данные пользователей и история цен не экспортировались. Обе таблицы используют InnoDB и utf8mb4_unicode_ci.

## users

| Поля | Содержание |
|---|---|
| login, email, password | Обязательные VARCHAR(255). Логин — первичный ключ, почта уникальна, пароль хранится как хеш bcrypt. |
| telegram_id | Уникальный ID. Старые значения без отметки подтверждения не участвуют в рассылке. |
| pending_telegram_id, telegram_verified_at | Запрошенный ID и время успешного подтверждения. До проверки кода рассылка отключена. |
| is_banned, is_admin, super_admin | Флаги TINYINT(1), исходное значение 0. |
| ban_date, banned_by, ban_reason и поля unban | Дата, инициатор и причина последней блокировки и разблокировки. |
| admin_add_date, admin_added_by, admin_add_reason и поля admin_remove | Сведения о выдаче и снятии роли. |
| sign_up_token, recovery_token, telegram_id_token | Поля подтверждения регистрации, восстановления и привязки. Каждому соответствует срок действия DATETIME с суффиксом _del_time. |
| coins_list | JSON-массив символов сохранённых торговых пар. |

## coin_prices

id BIGINT AUTO_INCREMENT — первичный ключ. symbol VARCHAR(50) и price DOUBLE обязательны. timestamp DATETIME по умолчанию получает CURRENT_TIMESTAMP. Составной индекс idx_symbol_timestamp по symbol и timestamp поддерживает выборку последних измерений одной пары.

Связь логическая. Элемент массива users.coins_list соответствует значению coin_prices.symbol. Для одной пары хранится много наблюдений. Ограничений FOREIGN KEY в фактической схеме нет.
