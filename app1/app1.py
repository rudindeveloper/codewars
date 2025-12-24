def convert(n: int) -> int:
    b = bin(n)[2:]
    return b.count('1')

assert convert(5) == 2

print("Тест пройден")