def convert(n: int) -> int:
    b = bin(n)[2:]
    return b.count('1')

print(convert(5))