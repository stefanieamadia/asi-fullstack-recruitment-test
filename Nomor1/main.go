package main

func main() {
	for n := 0; n <= 10; n++ {
		var faktorial uint64 = 1

		for i := 2; i <= n; i++ {
			faktorial *= uint64(i)
		}

		pangkat := uint64(1) << n
		hasil := (faktorial + pangkat - 1) / pangkat
		println("f(", n, ") =", hasil)
	}
}
