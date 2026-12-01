# Golden Rose Spiral. Author: Amer Karim
def ang(i: int) -> int:
    return (i * 13750) % 36000

def isq(n: int) -> int:
    r = 0
    while (r + 1) * (r + 1) <= n:
        r = r + 1
    return r

def rad(i: int) -> int:
    return isq(i * 10000)

def sectors(n: int) -> str:
    c = [0] * 8
    s = 0
    for i in range(1, n + 1):
        k = ang(i) // 4500
        c[k] = c[k] + 1
        s = (s + rad(i) * 7 + ang(i)) % 1000003
    o = ""
    for k in range(8):
        o = o + str(c[k]) + " "
    return o + "checksum " + str(s)

def main():
    print(sectors(300))
    print(sectors(800))

main()
