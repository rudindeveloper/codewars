function convert(n) {
    const r = n.toString(2);
    return r.split('').filter(n => n == 1).length;
}

console.log(convert(5));