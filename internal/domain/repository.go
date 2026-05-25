package domain

import "context"

// ConsumptionRepository define el contrato para acceder a los datos de consumo.
// Cualquier implementación (MySQL, PostgreSQL, mock) debe cumplir esta interfaz.
type ConsumptionRepository interface {
	GetByMeterIDsAndDateRange(ctx context.Context, meterIDs []int64, query ConsumptionQuery) ([]Consumption, error)
}

// AddressService define el contrato para consultar el microservicio externo de direcciones.
// Actualmente se usa un mock, pero puede reemplazarse por un cliente HTTP real.
type AddressService interface {
	GetAddressByMeterID(ctx context.Context, meterID int64) (string, error)
}
