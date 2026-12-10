package store

import (
	"context"
	"time"

	"github.com/hjhsamuel/magent/internal/store/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (d *Store) TurnComplete(
	ctx context.Context,
	runId string,
	turnFilter bson.M,
	message *schema.Message,
) error {
	session, err := d.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc context.Context) (any, error) {
		_, err = d.getCollection(schema.TurnCollection).UpdateOne(
			sc,
			turnFilter,
			bson.M{"$push": bson.M{"messages": message}},
		)
		if err != nil {
			return nil, err
		}

		_, err = d.getCollection(schema.SessionCollection).UpdateOne(
			sc,
			bson.M{"run_id": runId},
			bson.M{"$set": bson.M{
				"status":     schema.SessionStateCompleted,
				"updated_at": message.CreatedAt,
			}},
		)
		if err != nil {
			return nil, err
		}

		return nil, nil
	})
	return err
}

func (d *Store) StartTurn(
	ctx context.Context,
	sessionId bson.ObjectID,
	content string,
) (bson.ObjectID, uint64, error) {
	session, err := d.StartSession()
	if err != nil {
		return bson.ObjectID{}, 0, err
	}
	defer session.EndSession(ctx)

	var id bson.ObjectID
	var index uint64
	now := time.Now()
	_, err = session.WithTransaction(ctx, func(sc context.Context) (any, error) {
		result := d.getCollection(schema.SessionCollection).FindOneAndUpdate(
			sc,
			bson.M{"_id": sessionId, "status": bson.M{"$ne": schema.SessionStateRunning}},
			bson.M{
				"$set": bson.M{"status": schema.SessionStateRunning, "updated_at": now},
				"$inc": bson.M{"seq": 1},
			},
		)
		if err = result.Err(); err != nil {
			return nil, err
		}

		var obj schema.Session
		if err = result.Decode(&obj); err != nil {
			return nil, err
		}

		index = obj.Seq

		res, err := d.getCollection(schema.TurnCollection).InsertOne(sc, &schema.Turn{
			Session:   sessionId,
			Index:     obj.Seq,
			CreatedAt: now,
			Messages: []*schema.Message{
				{
					Role:      schema.MessageRoleUser,
					Content:   content,
					CreatedAt: now,
				},
			},
		})
		if err != nil {
			return nil, err
		}

		id = res.InsertedID.(bson.ObjectID)

		return nil, nil
	})
	if err != nil {
		return bson.ObjectID{}, 0, err
	}

	return id, index, nil
}

func (d *Store) UpdateTurn(ctx context.Context, filter, update bson.M) error {
	result, err := d.getCollection(schema.TurnCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if result.ModifiedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (d *Store) GetTurnList(
	ctx context.Context,
	filter bson.M,
	opts ...options.Lister[options.FindOptions],
) ([]*schema.Turn, error) {
	cursor, err := d.getCollection(schema.TurnCollection).Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var objs []*schema.Turn
	if err = cursor.All(ctx, &objs); err != nil {
		return nil, err
	}
	return objs, nil
}
