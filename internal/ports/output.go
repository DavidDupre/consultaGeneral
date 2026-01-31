package ports

import "ms-consultaGeneral/internal/domain"

type RadicadoRepository interface {
	GetRadicados(page, size int, filters map[string]string) (*domain.RadicadosResponse, error)
	GetRadicadoByID(radicadoID string) (*domain.Radicado, error)
	GetDepartments() (*domain.DepartmentsResponse, error)
	GetRadicadoTraceability(radicadoID string) ([]domain.RadicadoTraceability, error)
}
