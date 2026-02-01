package singleton

import (
	"fmt"
	"sync"
)

type singleton struct {
	// Add fields if needed
}

var instance *singleton
var once sync.Once

// Get instancce returns the singleton instance
func GetInstance() *singleton {
	once.Do(func() {
		fmt.Println("Creating singleton instance")
		instance = &singleton{}
	})
	return instance
}

/*
	sync.Once đảm bảo rằng hàm khởi tạo chỉ được gọi một lần duy nhất, bất kể có bao nhiêu goroutine gọi GetInstance().

	instance là một biến package-level lưu trữ singleton object.

	Go không hỗ trợ private constructors, nên bạn kiểm soát việc tạo instance thông qua hàm GetInstance().
*/
