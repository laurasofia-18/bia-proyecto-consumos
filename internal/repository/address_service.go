package repository

import (
	"context"
	"fmt"

	"github.com/bia-energy/consumption-service/internal/domain"
)

// mockAddressService retorna direcciones hardcodeadas por ID de medidor.
// Simula el microservicio externo de direcciones mientras no esté disponible.
// Para producción, reemplazar con un cliente HTTP real.
type mockAddressService struct{}


// NewMockAddressService crea una implementación mock del servicio de direcciones.
func NewMockAddressService() domain.AddressService {
	return &mockAddressService{}
}

func (m *mockAddressService) GetAddressByMeterID(_ context.Context, meterID int64) (string, error) {
	// Mapa de direcciones de ejemplo por ID de medidor
	addresses := map[int64]string{
		1: "Calle 123 # 45-67, Bogotá",
		2: "Carrera 80 # 12-34, Medellín",
		3: "Av. El Dorado # 89-10, Bogotá",
	}
	if addr, ok := addresses[meterID]; ok {
		return addr, nil
	}
	// Si el medidor no está en el mapa, retorna una dirección genérica
	return fmt.Sprintf("Dirección medidor %d", meterID), nil
}
