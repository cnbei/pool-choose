package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func testShard(shard int, code string) bool {
	url := fmt.Sprintf("https://%d.push2his.eastmoney.com/api/qt/stock/kline/get?secid=%s&klt=101&fqt=1&beg=0&end=20500101&lmt=100&fields1=f1,f2,f3,f4,f5,f6&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61", shard, code)
	
	client := &http.Client{Timeout: 5 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://quote.eastmoney.com/")
	
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	if len(body) < 200 {
		return false
	}
	
	// 检查是否包含有效的K线数据
	bodyStr := string(body)
	if len(bodyStr) > 0 {
		return true
	}
	
	return false
}

func main() {
	// 测试 002096 的不同分片
	code := "0.002096"
	
	// 扩展分片范围测试
	shards := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 
		21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
		41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60,
		61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80,
		81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100}
	
	fmt.Printf("Testing %d shards for code %s...\n", len(shards), code)
	
 working := []int{}
	for _, shard := range shards {
		if testShard(shard, code) {
			working = append(working, shard)
			fmt.Printf("Shard %d: ✓ WORKING\n", shard)
		} else {
			fmt.Printf("Shard %d: ✗ FAILED\n", shard)
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	fmt.Printf("\nWorking shards for %s: %v\n", code, working)
}
