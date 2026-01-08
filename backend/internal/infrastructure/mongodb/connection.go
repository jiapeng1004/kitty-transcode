package mongodb

import (
	"context"
	"fmt"

	"gin-statistic/internal/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

// MongoDB 封装了MongoDB客户端和数据库
type MongoDB struct {
	Client     *mongo.Client
	Database   *mongo.Database
	Collection *mongo.Collection
	logger     *zap.Logger
}

// NewMongoDB 创建一个新的MongoDB连接实例
func NewMongoDB(cfg *config.Config, log *zap.Logger) (*MongoDB, error) {
	// 创建客户端选项
	dburi := cfg.MongoDBURI
	if dburi == "" {
		if log != nil {
			log.Warn("MongoDB URI is empty")
		}
		return nil, nil
	}
	clientOptions := options.Client().ApplyURI(cfg.MongoDBURI)

	// 连接到MongoDB
	log.Info("Connecting to MongoDB", zap.String("uri", cfg.MongoDBURI))
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Error("Failed to connect to MongoDB", zap.Error(err))
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	// 检查连接
	log.Info("Pinging MongoDB")
	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Error("Failed to ping MongoDB", zap.Error(err))
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	// 获取数据库和集合
	db := client.Database(cfg.MongoDBDatabase)
	collection := db.Collection(cfg.MongoDBCollection)

	log.Info("Connected to MongoDB successfully",
		zap.String("database", cfg.MongoDBDatabase),
		zap.String("collection", cfg.MongoDBCollection),
	)

	return &MongoDB{
		Client:     client,
		Database:   db,
		Collection: collection,
		logger:     log,
	}, nil
}

// Close 关闭MongoDB连接
func (m *MongoDB) Close() error {
	m.logger.Info("Closing MongoDB connection")
	err := m.Client.Disconnect(context.Background())
	if err != nil {
		m.logger.Error("Failed to close MongoDB connection", zap.Error(err))
		return fmt.Errorf("failed to close mongodb connection: %w", err)
	}
	m.logger.Info("MongoDB connection closed successfully")
	return nil
}
