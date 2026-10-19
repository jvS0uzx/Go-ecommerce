package main

import (
	"fmt" // É um pacote usado para formartar e imprimir texto no console
	"log"
	"net/http"
	"os"
	
	
	"ecommerce-api/internal/config"
	"ecommerce-api/internal/handler"
	"ecommerce-api/internal/service"
	"ecommerce-api/internal/repository"
) 

func main() {
	fmt.Println("Iniciando a API...")


	db := config.ConnectDB()
	defer db.Close()

	repo := repository.NewProductRepository(db)
	svc := service.NewProductService(repo)
	productHand := handler.NewProductHandler(svc)

	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHand := handler.NewUserHandler(userSvc)





	r := handler.SetupRoutes(productHand, userHand)

	// PORT permite subir a API ao lado de outro serviço que já ocupe a 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server na porta " + port)
	err := http.ListenAndServe(":"+port, r)

	if err != nil {
		log.Fatal("Erro no servidor: ", err)
	}
}

