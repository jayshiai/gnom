def main():
    result = add(1, 2)
    print(result)

def add(a, b):
    return a + b

def multiply(a, b):
    return a * b

class Calculator:
    def __init__(self):
        self.value = 0

    def add(self, n):
        self.value += n

    def get_value(self):
        return self.value

if __name__ == "__main__":
    main()
