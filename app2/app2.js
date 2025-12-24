const assert = require("assert");

function check(text, end) {
    return text.endsWith(end);
}


assert.strictEqual(check("Andrey", "ey"), true, "Andrey должно заканчиваться на ey");
assert.strictEqual(check("Andrey", "aa"), false, "Andrey не должно заканчиваться на ey");

console.log("Все тесты пройдены успешно");
