package utils

import (
	"fmt"
	"runtime"
	"time"
)

// SystemUtils 系统工具集合
type SystemUtils struct{}

// Sys 全局系统工具实例
var Sys = &SystemUtils{}

// SystemInfo 系统信息结构体
type SystemInfo struct {
	GoVersion    string        `json:"go_version"`
	OS           string        `json:"os"`
	Arch         string        `json:"arch"`
	NumCPU       int           `json:"num_cpu"`
	NumGoroutine int           `json:"num_goroutine"`
	StartTime    time.Time     `json:"start_time"`
	Uptime       time.Duration `json:"uptime"`
}

// MemoryStats 内存统计信息
type MemoryStats struct {
	Alloc         uint64  `json:"alloc"`           // 当前分配的内存（字节）
	TotalAlloc    uint64  `json:"total_alloc"`     // 累计分配的内存（字节）
	Sys           uint64  `json:"sys"`             // 从系统获得的内存（字节）
	Lookups       uint64  `json:"lookups"`         // 查找次数
	Mallocs       uint64  `json:"mallocs"`         // 分配次数
	Frees         uint64  `json:"frees"`           // 释放次数
	HeapAlloc     uint64  `json:"heap_alloc"`      // 堆分配的内存
	HeapSys       uint64  `json:"heap_sys"`        // 堆系统内存
	HeapIdle      uint64  `json:"heap_idle"`       // 堆空闲内存
	HeapInuse     uint64  `json:"heap_inuse"`      // 堆使用中的内存
	HeapReleased  uint64  `json:"heap_released"`   // 释放给OS的内存
	HeapObjects   uint64  `json:"heap_objects"`    // 堆对象数量
	StackInuse    uint64  `json:"stack_inuse"`     // 栈使用中的内存
	StackSys      uint64  `json:"stack_sys"`       // 栈系统内存
	MSpanInuse    uint64  `json:"mspan_inuse"`     // MSpan使用中的内存
	MSpanSys      uint64  `json:"mspan_sys"`       // MSpan系统内存
	MCacheInuse   uint64  `json:"mcache_inuse"`    // MCache使用中的内存
	MCacheSys     uint64  `json:"mcache_sys"`      // MCache系统内存
	OtherSys      uint64  `json:"other_sys"`       // 其他系统内存
	GCSys         uint64  `json:"gc_sys"`          // GC系统内存
	NextGC        uint64  `json:"next_gc"`         // 下次GC目标
	LastGC        uint64  `json:"last_gc"`         // 上次GC时间
	NumGC         uint32  `json:"num_gc"`          // GC次数
	NumForcedGC   uint32  `json:"num_forced_gc"`   // 强制GC次数
	GCCPUFraction float64 `json:"gc_cpu_fraction"` // GC CPU占用比例
}

var startTime = time.Now()

// GetSystemInfo 获取系统信息
func (s *SystemUtils) GetSystemInfo() SystemInfo {
	return SystemInfo{
		GoVersion:    runtime.Version(),
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		NumCPU:       runtime.NumCPU(),
		NumGoroutine: runtime.NumGoroutine(),
		StartTime:    startTime,
		Uptime:       time.Since(startTime),
	}
}

// GetMemoryStats 获取内存统计信息
func (s *SystemUtils) GetMemoryStats() MemoryStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return MemoryStats{
		Alloc:         m.Alloc,
		TotalAlloc:    m.TotalAlloc,
		Sys:           m.Sys,
		Lookups:       m.Lookups,
		Mallocs:       m.Mallocs,
		Frees:         m.Frees,
		HeapAlloc:     m.HeapAlloc,
		HeapSys:       m.HeapSys,
		HeapIdle:      m.HeapIdle,
		HeapInuse:     m.HeapInuse,
		HeapReleased:  m.HeapReleased,
		HeapObjects:   m.HeapObjects,
		StackInuse:    m.StackInuse,
		StackSys:      m.StackSys,
		MSpanInuse:    m.MSpanInuse,
		MSpanSys:      m.MSpanSys,
		MCacheInuse:   m.MCacheInuse,
		MCacheSys:     m.MCacheSys,
		OtherSys:      m.OtherSys,
		GCSys:         m.GCSys,
		NextGC:        m.NextGC,
		LastGC:        m.LastGC,
		NumGC:         m.NumGC,
		NumForcedGC:   m.NumForcedGC,
		GCCPUFraction: m.GCCPUFraction,
	}
}

// GetMemoryUsageMB 获取内存使用量（MB）
func (s *SystemUtils) GetMemoryUsageMB() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024
}

// GetGoroutineCount 获取当前goroutine数量
func (s *SystemUtils) GetGoroutineCount() int {
	return runtime.NumGoroutine()
}

// GetUptime 获取程序运行时间
func (s *SystemUtils) GetUptime() time.Duration {
	return time.Since(startTime)
}

// ForceGC 强制执行垃圾回收
func (s *SystemUtils) ForceGC() {
	runtime.GC()
}

// GetGCStats 获取GC统计信息
func (s *SystemUtils) GetGCStats() (numGC uint32, lastGC time.Time, nextGC uint64) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return m.NumGC, time.Unix(0, int64(m.LastGC)), m.NextGC
}

// PrintMemStats 打印内存统计信息（用于调试）
func (s *SystemUtils) PrintMemStats() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("Memory Stats:\n")
	fmt.Printf("  Alloc = %d KB", bToKb(m.Alloc))
	fmt.Printf("  TotalAlloc = %d KB", bToKb(m.TotalAlloc))
	fmt.Printf("  Sys = %d KB", bToKb(m.Sys))
	fmt.Printf("  NumGC = %d\n", m.NumGC)
}

// bToKb 字节转KB
func bToKb(b uint64) uint64 {
	return b / 1024
}

// bToMb 字节转MB
func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}

// GetCaller 获取调用者信息
func (s *SystemUtils) GetCaller(skip int) (file string, line int, funcName string) {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return "unknown", 0, "unknown"
	}

	funcName = runtime.FuncForPC(pc).Name()
	return file, line, funcName
}

// GetStackTrace 获取调用栈信息
func (s *SystemUtils) GetStackTrace(skip int, depth int) []string {
	var stack []string

	for i := skip; i < skip+depth; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}

		funcName := runtime.FuncForPC(pc).Name()
		stack = append(stack, fmt.Sprintf("%s:%d %s", file, line, funcName))
	}

	return stack
}

// IsDebugMode 检查是否是调试模式
func (s *SystemUtils) IsDebugMode() bool {
	// 简单的调试模式检测
	return runtime.Compiler == "gc" && runtime.GOOS == "linux" || runtime.GOOS == "darwin"
}

// GetCompilerInfo 获取编译器信息
func (s *SystemUtils) GetCompilerInfo() string {
	return runtime.Compiler
}

// SetStartTime 设置程序启动时间（通常在main函数开始时调用）
func (s *SystemUtils) SetStartTime(t time.Time) {
	startTime = t
}

// GetStartTime 获取程序启动时间
func (s *SystemUtils) GetStartTime() time.Time {
	return startTime
}

// HealthCheck 简单的健康检查
func (s *SystemUtils) HealthCheck() map[string]interface{} {
	memStats := s.GetMemoryStats()
	sysInfo := s.GetSystemInfo()

	return map[string]interface{}{
		"status":     "healthy",
		"uptime":     s.GetUptime().String(),
		"memory_mb":  s.GetMemoryUsageMB(),
		"goroutines": s.GetGoroutineCount(),
		"gc_count":   memStats.NumGC,
		"go_version": sysInfo.GoVersion,
		"os":         sysInfo.OS,
		"arch":       sysInfo.Arch,
		"cpu_count":  sysInfo.NumCPU,
	}
}

// IsHighMemoryUsage 检查内存使用是否过高
func (s *SystemUtils) IsHighMemoryUsage(thresholdMB float64) bool {
	return s.GetMemoryUsageMB() > thresholdMB
}

// IsHighGoroutineCount 检查goroutine数量是否过高
func (s *SystemUtils) IsHighGoroutineCount(threshold int) bool {
	return s.GetGoroutineCount() > threshold
}

// GetResourceUsage 获取资源使用情况
func (s *SystemUtils) GetResourceUsage() map[string]interface{} {
	memStats := s.GetMemoryStats()

	return map[string]interface{}{
		"memory": map[string]interface{}{
			"alloc_mb":      float64(memStats.Alloc) / 1024 / 1024,
			"sys_mb":        float64(memStats.Sys) / 1024 / 1024,
			"heap_alloc_mb": float64(memStats.HeapAlloc) / 1024 / 1024,
			"heap_sys_mb":   float64(memStats.HeapSys) / 1024 / 1024,
		},
		"gc": map[string]interface{}{
			"num_gc":          memStats.NumGC,
			"gc_cpu_fraction": memStats.GCCPUFraction,
			"last_gc":         time.Unix(0, int64(memStats.LastGC)),
		},
		"goroutines": s.GetGoroutineCount(),
		"uptime":     s.GetUptime().String(),
	}
}
