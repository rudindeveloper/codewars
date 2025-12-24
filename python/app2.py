def check(text: str, end: str) -> bool:
    n = len(end)
    if text[-n:] == end:
        return True
    else:
        return False
    

def check2(text: str, end: str) -> bool:
    return text.endswith(end)


assert check("Andrey", "y") == True
assert check("Rudin", "in") == True
assert check("Moscow", "cow") == True
assert check("Test", "l") == False

assert check2("Andrey", "y") == True
assert check2("Rudin", "in") == True
assert check2("Moscow", "cow") == True
assert check2("Test", "l") == False

print("Все тесты пройдены")