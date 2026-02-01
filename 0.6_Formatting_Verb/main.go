package main

import "fmt"

func main() {
	ten := "Nguyễn Hữu Tiến"
	tuoi := 25
	chieuCao := 1.74
	daTotNghiep := true

	fmt.Printf("Kiễu dữ liệu của biến chieucao: %T \n", chieuCao)
	// Output: Kiểu dữ liệu của biến chieucao: float64

	fmt.Printf("Giá trị của biến tên là : %v \n", ten)
	// Output: Giá trị của biến tên là : Nguyễn Hữu Tiến

	fmt.Printf("Tên của tôi là %s, tôi %d tuổi .\n", ten, tuoi)
	// Output: Tên tôi là Nguyễn Hữu Tiến, tôi 25 tuổi

	fmt.Printf("Chiều cao của tôi là %.2f mét. \n", chieuCao)
	// Output: Chiều cao của tôi là 1.75 mét.

	fmt.Printf("Tôi đã tốt nghiệp đại họcL %t \n", daTotNghiep)
	// Output: Tôi đã tốt nghiệp đại học: true

	thongTin := fmt.Sprintf("Xin chào, %s! Bạn %d tuổi và cao %,1f mét.", ten, tuoi, chieuCao)
	fmt.Println(thongTin)
	// Output: Xin chào, Nguyễn Hữu Tiến! Bạn 25 tuổi và cao 1.74 mét.
	// Note: vì giá trị gốc là 1.74 nên khi sử dụng %.1f thì sẽ được làm tròn lên là 1.75

	fmt.Printf("Tên của bạn được viết là: %q\n", ten)
	// Output: Tên của bạn được viết là: "Nguyễn Hữu Tiến"

	fmt.Printf("Phần trăm: %d%%\n", tuoi)
	// Output: Phần trăm: 25%
}
