package database

import (
	types "Telegram/Core/Types"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (c *Database) SetCollections(col string) {
	c.Collection = col
}

func (c *Database) DumpStruct(slot *types.CreateSlotPayload) error {
	collection := c.Db.Collection(c.Collection)

	bsonData := types.NewSlotInstance(slot)

	_, err := collection.InsertOne(context.Background(), bsonData)

	if err != nil {
		return err
	}

	return nil
}

func (c *Database) GetSlotByPID(pid string) (*types.CreateSlotBson, error) {
	collection := c.Db.Collection(c.Collection)

	filter := bson.M{"PID": pid}

	var Response *types.CreateSlotBson

	err := collection.FindOne(context.Background(), filter).Decode(&Response)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, types.NoUser
		}

		return nil, err
	}

	return Response, nil
}

func (c *Database) DeleteUserByPID(pid string) error {
	collection := c.Db.Collection(c.Collection)

	filter := bson.M{"PID": pid}

	err := collection.FindOneAndDelete(context.Background(), filter).Err()

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return types.NoUser
		}

		return err
	}

	return nil
}

func (c *Database) EditSlot(slot *types.CreateSlotPayload) error {
	collection := c.Db.Collection(c.Collection)

	filter := bson.M{"PID": slot.PID}

	update := bson.M{
		"$set": bson.M{
			"ChannelLink":      slot.ChannelLink,
			"Duration":         int(slot.Duration),
			"SubscriptionType": slot.SubscriptionType,
			"Delay":            slot.Delay,
		},
	}

	_, err := collection.UpdateOne(context.Background(), filter, update)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return types.NoUser
		}

		return err
	}

	return nil
}

func (c *Database) EditSlotBson(slot *types.CreateSlotBson) error {
	collection := c.Db.Collection(c.Collection)

	filter := bson.M{"PID": slot.PID}

	update := bson.M{
		"$set": bson.M{
			"ChannelLink":      slot.ChannelLink,
			"Duration":         slot.Duration,
			"SubscriptionType": slot.SubscriptionType,
			"Delay":            slot.Delay,
			"Groups":           slot.Groups,
			"Accounts":         slot.Accounts,
			"MessagesSent":     slot.MessagesSent,
			"Iterations":       slot.Iterations,
			"MessageFails":     slot.MessageFails,
			"TimeLeft":         int64(slot.Duration) - time.Now().Unix(),
			"Subscription":     slot.Subscription,
		},
	}

	_, err := collection.UpdateOne(context.Background(), filter, update)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return types.NoUser
		}

		return err
	}

	return nil
}

func (c *Database) GetAllSlots() ([]*types.CreateSlotBson, error) {
	collection := c.Db.Collection(c.Collection)

	cursor, err := collection.Find(context.Background(), bson.M{})

	if err != nil {
		return nil, err
	}

	defer cursor.Close(context.Background())

	var results []*types.CreateSlotBson

	for cursor.Next(context.Background()) {
		var slot types.CreateSlotBson

		if err := cursor.Decode(&slot); err != nil {
			return nil, err
		}

		results = append(results, &slot)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
