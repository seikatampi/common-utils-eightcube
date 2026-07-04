package service

import (
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/domain"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/dto"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/errs"
)

type Service interface {
	GetAll(limit, offset *int) ([]*dto.Key, *errs.AppError)
	GetByID(id string) (*dto.Key, *errs.AppError)
	Create(s *dto.Key) *errs.AppError
	Update(s *dto.Key) *errs.AppError
	Delete(id string) *errs.AppError
}

type keyService struct {
	repo domain.Repository
}

func NewKeyService(repo domain.Repository) Service {
	return &keyService{
		repo: repo,
	}
}

// func (svc *userService) Delete(id string) errs.AppError { return svc.repo.Delete(id) }

func (svc *keyService) GetAll(limit, offset *int) ([]*dto.Key, *errs.AppError) {

	res, err := svc.repo.GetAll(limit, offset)
	if err != nil {

	}
	var response []*dto.Key
	for _, datas := range res {
		reportsDto := datas.ToDto()
		response = append(response, &reportsDto)
	}
	return response, nil
}

func (svc *keyService) GetByID(id string) (*dto.Key, *errs.AppError) {

	res, err := svc.repo.GetByID(id)
	if err != nil {

	}
	response := res.ToDto()
	return &response, nil
}

func (svc *keyService) Create(s *dto.Key) *errs.AppError {

	req := domain.NewApiKeyCreate(s)
	err := svc.repo.Create(req)
	if err != nil {

	}
	return nil
}

func (svc *keyService) Update(r *dto.Key) *errs.AppError {
	req := domain.NewApiKeyUpdate(r)
	err := svc.repo.Update(req)
	if err != nil {

	}
	return nil
}

func (svc *keyService) Delete(id string) *errs.AppError {
	err := svc.repo.Delete(id)
	if err != nil {

	}
	return nil
}
