package main

type AuthService struct{ repo *UserRepo }

func NewAuthService(r *UserRepo) *AuthService { return &AuthService{repo: r} }

func (s *AuthService) Register(u, p string) error {
	return s.repo.Create(u, p)
}

func (s *AuthService) Login(u, p string) (bool, error) {
	ok, err := s.repo.Validate(u, p)
	return ok, err
}
