package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// TicketPool 表示一个票池，模拟真实售票系统中的票库存。
// 多个用户（goroutine）会同时访问它，所以需要用互斥锁保证数据安全。
type TicketPool struct {
	mu    sync.Mutex // 互斥锁：同一时刻只允许一个 goroutine 修改票池数据，防止"超卖"
	total int        // 总票数：票池初始化时设定，不会变化
	sold  int        // 已售出票数：每成功售出一张就 +1
}

// Buy 尝试为指定用户购买一张票。
//
// 返回值：
//   - bool：true 表示购票成功，false 表示票已售罄
//   - int：购票成功时返回票号（从 1 开始），失败时返回 0
//
// 为什么要加锁？
// 假设有两个 goroutine 同时执行到 "if tp.sold >= tp.total" 这一行，
// 此时 sold=9, total=10，两个 goroutine 都判断"还有票"，
// 然后都执行 sold++，结果 sold 变成 11，超卖了！
// 加锁后，同一时刻只有一个 goroutine 能进入这段代码，彻底避免超卖。
func (tp *TicketPool) Buy(user string) (bool, int) {
	tp.mu.Lock()         // 加锁：其他 goroutine 到这里会阻塞等待
	defer tp.mu.Unlock() // 函数返回时自动解锁，无论是否发生错误

	// 检查是否还有剩余票
	if tp.sold >= tp.total {
		return false, 0 // 票已售罄，购票失败
	}

	// 售出一张票：先自增，再用自增后的值作为票号
	tp.sold++
	ticketNo := tp.sold
	return true, ticketNo
}

// Remaining 返回当前剩余票数。
// 读取数据时也需要加锁，防止读到"写了一半"的脏数据。
func (tp *TicketPool) Remaining() int {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	return tp.total - tp.sold
}

func main() {
	// 配置参数
	const (
		totalTickets = 10 // 总票数（故意设少，制造竞争）
		totalUsers   = 50 // 参与抢票的用户数
	)

	// 初始化票池
	pool := &TicketPool{total: totalTickets}

	// WaitGroup 用于等待所有 goroutine 完成。
	// 每启动一个 goroutine 就 Add(1)，goroutine 结束时调用 Done()，
	// 主 goroutine 调用 Wait() 阻塞直到计数归零。
	var wg sync.WaitGroup

	// results 是一个带缓冲的 channel，用于收集每个用户的抢票结果。
	// 缓冲大小设为 totalUsers，这样 goroutine 写入时不会阻塞（即使主 goroutine 还没开始读）。
	results := make(chan string, totalUsers)

	fmt.Printf("=== 抢票开始：共 %d 张票，%d 人参与 ===\n\n", totalTickets, totalUsers)

	// 启动 totalUsers 个 goroutine，模拟多用户同时抢票
	for i := 1; i <= totalUsers; i++ {
		wg.Add(1) // 每启动一个 goroutine，计数 +1

		// 用匿名函数启动 goroutine。
		// 注意：必须把 i 作为参数传入（userID），
		// 否则所有 goroutine 共享同一个变量 i，等 goroutine 真正执行时 i 可能已经变了。
		go func(userID int) {
			defer wg.Done() // goroutine 结束时计数 -1，通知 WaitGroup

			// 模拟网络延迟：每个用户随机等待 0~100 毫秒才发出请求。
			// 这让抢票顺序变得随机，更贴近真实场景。
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)

			userName := fmt.Sprintf("用户%02d", userID) // %02d：不足两位补零，如 "用户01"
			ok, ticketNo := pool.Buy(userName)

			if ok {
				// 抢票成功：记录票号
				results <- fmt.Sprintf("✅ %s 抢到票！票号：%03d", userName, ticketNo)
			} else {
				// 抢票失败：票已售罄
				results <- fmt.Sprintf("❌ %s 没抢到票，已售罄", userName)
			}
		}(i) // 把当前的 i 值传入，固定住这个 goroutine 对应的用户编号
	}

	// 启动一个"守门"goroutine：等所有抢票 goroutine 都结束后，关闭 channel。
	// 关闭 channel 后，下面的 for range 循环才会正常退出（否则会永远阻塞等待新数据）。
	// 为什么要单独开一个 goroutine？
	// 因为 wg.Wait() 会阻塞，如果在主 goroutine 里调用，就无法同时执行下面的 for range。
	go func() {
		wg.Wait()      // 阻塞，直到所有抢票 goroutine 都调用了 Done()
		close(results) // 关闭 channel，通知接收方"没有更多数据了"
	}()

	// 从 channel 中读取并打印所有结果。
	// for range 会持续读取，直到 channel 被关闭且数据读完为止。
	successCount := 0
	for msg := range results {
		fmt.Println(msg)
		// 判断是否是成功消息（以 ✅ 的 UTF-8 编码开头，占 3 个字节）
		if len(msg) > 0 && msg[:3] == "✅" {
			successCount++
		}
	}

	// 打印最终统计
	fmt.Printf("\n=== 抢票结束：共售出 %d 张，剩余 %d 张 ===\n", successCount, pool.Remaining())
}
