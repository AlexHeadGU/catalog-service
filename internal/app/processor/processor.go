package processor

import (
	"context"
	"sync"
)

type Processor interface {
	StartAsync(ctx context.Context, wg *sync.WaitGroup)
}

// TODO: Объявите тип ProcessorFunc — функцию с такой же сигнатурой,
// как метод StartAsync.
// Реализуйте для ProcessorFunc метод StartAsync,
// чтобы она удовлетворяла интерфейсу Processor.
// Аналог: http.HandlerFunc в стандартной библиотеке.

type ProcessorFunc func(context.Context, *sync.WaitGroup)

func (pf ProcessorFunc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	pf(ctx, wg)
}
