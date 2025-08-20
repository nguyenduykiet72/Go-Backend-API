package services

import "go-ecommerce-backend-api/internal/repos"

type UserService struct {
	userRepo *repos.UserRepo
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repos.NewUserRepo(),
	}
}

func (us *UserService) GetUserInfo() string {
	return us.userRepo.GetInfoUser()
}
