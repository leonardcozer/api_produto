package repository

import (
	"context"
	"errors"
	"time"

	"api-go-arquitetura/internal/database"
	"api-go-arquitetura/internal/produto/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ...existing code...
