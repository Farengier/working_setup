Программа читает stdin, парсит url-encoded значения и отдает результат в stdout

Применение: скопировать ссылку с русскими символами из браузера

## Пример
Есть ссылка (а она может быть куда длиннее)
    https://www.google.com/search?q=%D0%9F%D0%BE%D0%B4%D1%81%D0%BA%D0%B0%D0%B6%D0%B8+%D0%BF%D0%BE+sql+INSERT+INTO+mytable
Копировать такое в чат - не красиво
Используем bin/urldecode.sh и получаем в буфере обмена читаемое
    https://www.google.com/search?q=Подскажи+по+sql+INSERT+INTO+mytable
