package repository

import (
	"context"
	"fmt"
	entity2 "gin-statistic/internal/domain/entity"
	valueobject2 "gin-statistic/internal/domain/valueobject"
	"gin-statistic/internal/infrastructure/mongodb"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// MongoClickRepository 是 ClickRepository 的 MongoDB 实现
type MongoClickRepository struct {
	mongoDB *mongodb.MongoDB
}

// NewMongoClickRepository 创建一个新的 MongoClickRepository 实例
func NewMongoClickRepository(mongoDB *mongodb.MongoDB) *MongoClickRepository {
	if nil == mongoDB {
		return nil
	}
	return &MongoClickRepository{
		mongoDB: mongoDB,
	}
}

// mongoClickDocument 表示 MongoDB 中的点击文档
type mongoClickDocument struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	URL       string             `bson:"url"`
	IP        string             `bson:"ip"`
	UserAgent string             `bson:"user_agent"`
	Referer   string             `bson:"referer"`
	CreatedAt primitive.DateTime `bson:"created_at"`
}

// entityToDocument 将 Click 实体转换为 MongoDB 文档
func entityToDocument(click *entity2.Click) (*mongoClickDocument, error) {
	// 如果ID不为空，尝试解析为ObjectID
	var id primitive.ObjectID
	var err error

	if click.ID != "" {
		id, err = primitive.ObjectIDFromHex(click.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid click ID: %w", err)
		}
	}

	return &mongoClickDocument{
		ID:        id,
		URL:       click.URL,
		IP:        click.IP.Value(),
		UserAgent: click.UserAgent.Value(),
		Referer:   click.Referer,
		CreatedAt: primitive.NewDateTimeFromTime(click.CreatedAt),
	}, nil
}

// documentToEntity 将 MongoDB 文档转换为 Click 实体
func documentToEntity(doc *mongoClickDocument) (*entity2.Click, error) {
	// 创建IP地址值对象
	ipAddr, err := valueobject2.NewIPAddress(doc.IP)
	if err != nil {
		return nil, err
	}

	// 创建用户代理值对象
	userAgent := valueobject2.NewUserAgent(doc.UserAgent)

	// 创建点击实体
	click := entity2.NewClick(doc.URL, ipAddr, userAgent, doc.Referer)

	// 设置ID
	click.SetID(doc.ID.Hex())

	return click, nil
}

// Create 创建一条点击记录
func (r *MongoClickRepository) Create(click *entity2.Click) error {
	// 转换为MongoDB文档
	doc, err := entityToDocument(click)
	if err != nil {
		return err
	}

	// 插入文档
	result, err := r.mongoDB.Collection.InsertOne(context.Background(), doc)
	if err != nil {
		return fmt.Errorf("failed to insert click into mongodb: %w", err)
	}

	// 设置生成的ID回实体
	id, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return fmt.Errorf("failed to get inserted ID")
	}

	click.SetID(id.Hex())

	return nil
}

// FindByID 根据ID查找点击记录
func (r *MongoClickRepository) FindByID(id string) (*entity2.Click, error) {
	// 解析ID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid click ID: %w", err)
	}

	// 查询文档
	var doc mongoClickDocument
	err = r.mongoDB.Collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("click not found: %s", id)
		}
		return nil, fmt.Errorf("failed to find click: %w", err)
	}

	// 转换为实体
	return documentToEntity(&doc)
}

// FindAll 查找所有点击记录
func (r *MongoClickRepository) FindAll() ([]*entity2.Click, error) {
	// 查询所有文档
	cursor, err := r.mongoDB.Collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to find all clicks: %w", err)
	}
	defer cursor.Close(context.Background())

	// 遍历结果
	var docs []mongoClickDocument
	err = cursor.All(context.Background(), &docs)
	if err != nil {
		return nil, fmt.Errorf("failed to decode clicks: %w", err)
	}

	// 转换为实体列表
	clicks := make([]*entity2.Click, len(docs))
	for i, doc := range docs {
		click, err := documentToEntity(&doc)
		if err != nil {
			return nil, err
		}
		clicks[i] = click
	}

	return clicks, nil
}

// Count 统计点击记录总数
func (r *MongoClickRepository) Count() (int64, error) {
	count, err := r.mongoDB.Collection.CountDocuments(context.Background(), bson.M{})
	if err != nil {
		return 0, fmt.Errorf("failed to count clicks: %w", err)
	}

	return count, nil
}
