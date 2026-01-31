package application

import (
	"ms-consultaGeneral/internal/domain"
	"ms-consultaGeneral/internal/ports"
)

type RadicadoServiceImpl struct {
	repository ports.RadicadoRepository
}

func NewRadicadoService(repository ports.RadicadoRepository) *RadicadoServiceImpl {
	return &RadicadoServiceImpl{
		repository: repository,
	}
}

func (s *RadicadoServiceImpl) GetRadicados(page, size int, filters map[string]string) (*domain.RadicadosResponse, error) {
	return s.repository.GetRadicados(page, size, filters)
}

func (s *RadicadoServiceImpl) GetRadicadoByID(radicadoID string) (*domain.Radicado, error) {
	return s.repository.GetRadicadoByID(radicadoID)
}

func (s *RadicadoServiceImpl) GetDepartments() (*domain.DepartmentsResponse, error) {
	return s.repository.GetDepartments()
}

func (s *RadicadoServiceImpl) GetRadicadoTraceability(radicadoID string) ([]domain.RadicadoTraceability, error) {
	return s.repository.GetRadicadoTraceability(radicadoID)
}
