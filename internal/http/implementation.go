package transport_http

type EpgAggregatorServer struct{}

// Проверяем, что реализация (EpgAggregatorServer) соответствует интерфейсу (ServerInterface).
var _ ServerInterface = (*EpgAggregatorServer)(nil)
