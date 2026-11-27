package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
	yaml "gopkg.in/yaml.v3"
)

var (
	// Service's local database
	db *Database

	// Last digit of minutes and seconds will be removed
	// from the queries as keys to make caching to work.
	// Otherwise every single refresh will produce a new cache entry
	reDatetimeLimit = regexp.MustCompile(`( AND datetime BETWEEN '\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:)\d{2}(\.000Z' AND '\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:)\d{2}(\.000Z')( LIMIT (\d*,)?\d*)?$`)
)

/*
 * Structure to hold access to the collections of the local database
 */
type Database struct {
	// When user signs in a new session is created and added to
	// this collection. Sessions expire after a predefined time
	Sessions *mongo.Collection

	// Definitions of connections and processors
	Definitions *mongo.Collection

	// Query formats
	Formats *mongo.Collection

	// Graph nodes styles
	Groups *mongo.Collection

	// Registered users
	Users *mongo.Collection

	// Saved shared dasboards
	Dashboards *mongo.Collection

	// Users notes for the graph elements
	Notes *mongo.Collection

	// Cached requests and results for a faster response
	// when identical request happens
	Cache *mongo.Collection

	// Graph global UI settings
	Settings *mongo.Collection
}

/*
 * Structure to describe a cache entry
 */
type Cache struct {
	// Graph relations data
	Relations []map[string]any `bson:"relations"`

	// Statistics info
	Stats map[string]any `bson:"stats"`

	// Record creation timestamp for the TTL
	Ts time.Time `bson:"ts"`
}

/*
 * Create a connection to the database and its collections
 */
func setupDatabase() error {
	// Database log in credentials
	credential := options.Credential{
		AuthSource: MONGO_DB_NAME,
		Username:   MONGO_USER,
		Password:   MONGO_PASSWORD,
	}

	client, err := mongo.Connect(options.Client().
		SetAuth(credential).
		SetHosts([]string{MONGO_HOST}))
	if err != nil {
		return fmt.Errorf("Can't create a MongoDB client: %s", err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.Database.Timeout)*time.Second)
	defer cancel()

	// Check the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("Can't ping the database: %s", err.Error())
	}

	// Set global variable
	db = &Database{
		Sessions:    client.Database(MONGO_DB_NAME).Collection(config.Database.Sessions),
		Definitions: client.Database(MONGO_DB_NAME).Collection(config.Database.Definitions),
		Formats:     client.Database(MONGO_DB_NAME).Collection(config.Database.Formats),
		Groups:      client.Database(MONGO_DB_NAME).Collection(config.Database.Groups),
		Users:       client.Database(MONGO_DB_NAME).Collection(config.Database.Users),
		Dashboards:  client.Database(MONGO_DB_NAME).Collection(config.Database.Dashboards),
		Notes:       client.Database(MONGO_DB_NAME).Collection(config.Database.Notes),
		Cache:       client.Database(MONGO_DB_NAME).Collection(config.Database.Cache),
		Settings:    client.Database(MONGO_DB_NAME).Collection(config.Database.Settings),
	}

	db.prepare()
	db.setCacheTTL()

	log.Debug().Msg("Database successfully connected")

	return nil
}

/*
 * Prepare initial database content
 * in case of a fresh installation or a new collection
 */
func (d *Database) prepare() {
	// Setup graph UI settings
	settings := &GraphSettings{}
	filter := bson.M{"_id": "graph"}

	ctx, cancel := d.newContext()
	defer cancel()

	// Create initial settings
	err := d.Settings.FindOne(ctx, filter).Decode(settings)
	if err == mongo.ErrNoDocuments {
		settings = &GraphSettings{
			ID: "graph",

			NodeSize:        10,
			BorderWidth:     1,
			BGcolor:         "#f00",
			BorderColor:     "#000",
			NodeFontSize:    20,
			Shadow:          true,
			EdgeWidth:       2,
			EdgeColor:       "#f00",
			EdgeFontSize:    16,
			EdgeFontColor:   "#888",
			Arrow:           true,
			Smooth:          false,
			Hover:           true,
			MultiSelect:     true,
			HideEdgesOnDrag: false,
		}

		_, err := d.Settings.InsertOne(ctx, settings)
		if err != nil {
			log.Error().Msg("Can't prepare graph UI settings: " + err.Error())
			return
		}

		log.Info().Msg("Graph UI settings prepared")

	} else if err != nil {
		log.Error().Msg("Can't check graph UI settings: " + err.Error())
	}

	// Create demo data source definition
	definition := &Definition{}

	err = d.Definitions.FindOne(ctx, bson.M{}).Decode(definition)
	if err == mongo.ErrNoDocuments {
		sourceDemo, err := loadFileIntoString("files/source.yaml.example")
		if err != nil {
			log.Error().Msg("Can't prepare demo source definition: " + err.Error())
			return
		}

		processorDemo, err := loadFileIntoString("files/processor.yaml.example")
		if err != nil {
			log.Error().Msg("Can't prepare demo processor definition: " + err.Error())
			return
		}

		definition = &Definition{
			ID:      "Source demo",
			Type:    "source",
			Content: sourceDemo,
			Enable:  true,
		}

		_, err = d.Definitions.InsertOne(ctx, definition)
		if err != nil {
			log.Error().Msg("Can't insert demo source definition: " + err.Error())
			return
		}

		definition = &Definition{
			ID:      "Processor demo",
			Type:    "processor",
			Content: processorDemo,
			Enable:  false,
		}

		_, err = d.Definitions.InsertOne(ctx, definition)
		if err != nil {
			log.Error().Msg("Can't insert demo processor definition: " + err.Error())
			return
		}

		log.Info().Msg("Demo definitions prepared")

	} else if err != nil {
		log.Error().Msg("Can't check demo definitions: " + err.Error())
	}

	// Create demo query formatting rules
	formats := &Formats{}
	filter = bson.M{"_id": "rules"}

	err = d.Formats.FindOne(ctx, filter).Decode(formats)
	if err == mongo.ErrNoDocuments {
		formatsDemo, err := loadFileIntoString("files/formats.yaml.example")
		if err != nil {
			log.Error().Msg("Can't prepare demo formats: " + err.Error())
			return
		}

		formats = &Formats{
			ID:      "rules",
			Content: formatsDemo,
		}

		_, err = d.Formats.InsertOne(ctx, formats)
		if err != nil {
			log.Error().Msg("Can't insert demo formats: " + err.Error())
			return
		}

		log.Info().Msg("Demo formats prepared")

	} else if err != nil {
		log.Error().Msg("Can't check demo formats: " + err.Error())
	}

	// Create demo graph nodes styling groups
	groups := &Groups{}
	filter = bson.M{"_id": "list"}

	err = d.Groups.FindOne(ctx, filter).Decode(groups)
	if err == mongo.ErrNoDocuments {
		groupsDemo, err := loadFileIntoString("files/groups.json.example")
		if err != nil {
			log.Error().Msg("Can't prepare demo groups: " + err.Error())
			return
		}

		groups = &Groups{
			ID:      "list",
			Content: groupsDemo,
		}

		_, err = d.Groups.InsertOne(ctx, groups)
		if err != nil {
			log.Error().Msg("Can't insert demo groups: " + err.Error())
			return
		}

		log.Info().Msg("Demo groups prepared")

	} else if err != nil {
		log.Error().Msg("Can't check demo groups: " + err.Error())
	}

	// Create admin user
	account := &Account{}

	err = d.Users.FindOne(ctx, bson.M{}).Decode(account)
	if err == mongo.ErrNoDocuments {

		hash, err := bcrypt.GenerateFromPassword([]byte(GRAPHOSCOPE_ROOT_PASSWORD), 5)
		if err != nil {
			log.Error().Msg("Error while hashing admin password: " + err.Error())
			return
		}

		account = &Account{
			Username:   GRAPHOSCOPE_ROOT_USER,
			Password:   string(hash),
			UUID:       uuid.NewString(),
			Filters:    []map[string]*Filter{make(map[string]*Filter), make(map[string]*Filter)},
			Dashboards: make(map[string]*Dashboard),
			Options: &Options{
				StabilizationTime: config.StabilizationTime,
				Limit:             0,
			},
			Uploads: &Uploads{
				In:  make(map[string]*Upload),
				Out: []string{},
			},
			Admin:         true,
			Notifications: []*Notification{},
			LastActive:    time.Now(),
		}

		_, err = db.Users.InsertOne(ctx, account)
		if err != nil {
			log.Error().Msg("Can't insert admin user: " + err.Error())
			return
		}

		log.Info().Msg("Admin user prepared")

	} else if err != nil {
		log.Error().Msg("Can't check admin user: " + err.Error())
	}
}

/*
 * Registered users management
 */

/*
 * Return account by its name
 */
func (d *Database) getAccount(name string) (*Account, error) {
	account := &Account{}
	filter := bson.M{"username": name}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Users.FindOne(ctx, filter).Decode(account)
	if err != nil {
		return nil, err
	}

	// Update struct fields in case database entry's fields has changed
	err = account.adoptFields()
	if err != nil {
		return nil, err
	}

	// Update user's last active time
	err = account.update("lastActive", time.Now())
	if err != nil {
		return nil, fmt.Errorf("Can't update account to set 'lastActive' time: %s", err.Error())
	}

	return account, nil
}

/*
 * Return account by its UUID
 */
func (d *Database) getAccountByUUID(uuid string) (*Account, error) {
	account := &Account{}
	filter := bson.M{"uuid": uuid}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Users.FindOne(ctx, filter).Decode(account)
	if err != nil {
		return nil, err
	}

	// Update struct fields in case database entry's fields has changed
	err = account.adoptFields()
	if err != nil {
		return nil, err
	}

	// Update user's last active time
	err = account.update("lastActive", time.Now())
	if err != nil {
		return nil, fmt.Errorf("Can't update account to set 'lastActive' time: %s", err.Error())
	}

	return account, nil
}

/*
 * Return all accounts
 */
func (d *Database) getAccounts() ([]*Account, error) {
	accounts := []*Account{}

	// Find all entries
	ctx, cancel := d.newContext()
	defer cancel()

	cursor, err := d.Users.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// Decode results one by one
	for cursor.Next(ctx) {
		account := &Account{}

		err := cursor.Decode(&account)
		if err != nil {
			return nil, err
		}

		// Update struct fields in case database entry's fields has changed
		err = account.adoptFields()
		if err != nil {
			return nil, err
		}

		accounts = append(accounts, account)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	// Sort by usernames.
	// MongoDB itselt sorting is numeric first, then upper case letters, then lower case letters last,
	// but we want it to be case insensitive
	sort.Slice(accounts, func(i, j int) bool {
		return strings.ToLower(accounts[i].Username) < strings.ToLower(accounts[j].Username)
	})

	// Return accounts
	return accounts, nil
}

/*
 * Delete account by its username
 */
func (d *Database) deleteAccount(username string) error {
	filter := bson.M{"username": username}

	ctx, cancel := d.newContext()
	defer cancel()

	res, err := d.Users.DeleteOne(ctx, filter)

	if res.DeletedCount == 0 {
		log.Error().
			Str("username", username).
			Msg("No accounts were deleted")

		return fmt.Errorf("No accounts were deleted")
	}

	return err
}

/*
 * Delete user session by its username
 * when user signs out or is deleted
 */
func (d *Database) deleteSession(username string, w http.ResponseWriter, r *http.Request) error {
	// Delete from a database
	filter := bson.M{"data": bson.M{"username": username}}

	ctx, cancel := d.newContext()
	defer cancel()

	res, err := d.Sessions.DeleteOne(ctx, filter)
	if res.DeletedCount == 0 {
		log.Debug().
			Str("username", username).
			Msg("No sessions were deleted")

		return errSessionNotExists
	}
	if err != nil {
		return fmt.Errorf("Can't delete session: %s", err.Error())
	}

	// Delete Web session if exists
	if r != nil {
		session, err := sessions.Get(r, config.Sessions.CookieName)
		if err != nil {
			return fmt.Errorf("Can't get session to delete: %s", err.Error())
		}

		session.Options.MaxAge = -1

		if err = session.Save(r, w); err != nil {
			return err
		}
	}

	// Close Websocket connection if exists
	onlineMu.RLock()
	if account, exists := online[username]; exists {
		account.Session.Websocket.Close()
	}
	onlineMu.RUnlock()

	return nil
}

/*
 * Return all shared dashboards.
 * Return at least empty map to be able to iterate it
 */
func (d *Database) getSharedDashboards() (map[string]*Dashboard, error) {
	dashboards := make(map[string]*Dashboard)

	// Find all entries
	ctx, cancel := d.newContext()
	defer cancel()

	cursor, err := d.Dashboards.Find(ctx, bson.M{})
	if err != nil {
		return dashboards, err
	}
	defer cursor.Close(ctx)

	// Decode results one by one
	for cursor.Next(ctx) {
		result := &Dashboard{}

		err := cursor.Decode(&result)
		if err != nil {
			return dashboards, err
		}

		dashboards[result.Name] = result
	}
	if err := cursor.Err(); err != nil {
		return dashboards, err
	}

	return dashboards, nil
}

/*
 * Manage users notes for the graph elements
 */

/*
 * Get notes for the given graph element by its value
 */
func (d *Database) getNotes(id string) (string, error) {
	note := make(map[string]string)
	filter := bson.M{"_id": id}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Notes.FindOne(ctx, filter).Decode(&note)
	if err == mongo.ErrNoDocuments {
		log.Debug().
			Str("id", id).
			Msg("Element notes do not exist in a database")
		return "", nil

	} else if err != nil {
		return "", err
	}

	log.Debug().
		Str("id", id).
		Str("notes", note["value"]).
		Msg("Notes found")

	return note["value"], nil
}

/*
 * Set notes for the given graph element.
 * Receives graph element's value and a note to apply
 */
func (d *Database) setNotes(id, value string) error {
	// Delete note if new value is empty
	if value == "" {
		err := d.delNotes(id)
		if err != nil {
			return err
		}

	} else {
		note := &bson.M{
			"_id":   id,
			"value": value,
		}

		filter := bson.M{"_id": id}
		update := bson.M{"$set": note}

		opts := options.UpdateOne().SetUpsert(true)

		ctx, cancel := d.newContext()
		defer cancel()

		_, err := d.Notes.UpdateOne(ctx, filter, update, opts)
		if err != nil {
			return err
		}
	}

	return nil
}

/*
 * Delete notes for the given graph element by its value
 */
func (d *Database) delNotes(id string) error {
	filter := bson.M{"_id": id}

	ctx, cancel := d.newContext()
	defer cancel()

	res, err := d.Notes.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		log.Debug().
			Str("id", id).
			Msg("No notes were deleted")

		return fmt.Errorf("No notes were deleted")
	}

	return nil
}

/*
 * Manage cache
 */

/*
 * Get cache value by a query text
 */
func (d *Database) getCache(query string) (*Cache, error) {
	cache := &Cache{}
	filter := bson.M{"_id": reDatetimeLimit.ReplaceAllString(query, "$1..$2..$3$4")}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Cache.FindOne(ctx, filter).Decode(cache)
	if err == mongo.ErrNoDocuments {
		log.Debug().
			Str("query", query).
			Msg("Key does not exist in cache")
		return nil, nil

	} else if err != nil {
		return nil, err
	}

	return cache, nil
}

/*
 * Cache the data sources responses.
 * Receives user's query as a key, relations and statistics from data sources
 */
func (d *Database) setCache(query string, relations []map[string]any, stats map[string]any) {
	cache := &Cache{
		Relations: relations,
		Stats:     stats,
		Ts:        time.Now(),
	}

	filter := bson.M{"_id": reDatetimeLimit.ReplaceAllString(query, "$1..$2..$3$4")}
	update := bson.M{"$set": cache}

	opts := options.UpdateOne().SetUpsert(true)

	// Sometimes identical operations happen concurrently and
	// the same MongoDB key may appear again, so use "UpdateOne" instead of "InsertOne"
	ctx, cancel := d.newContext()
	defer cancel()

	_, err := d.Cache.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		log.Error().Msgf("Can't save '%s' relations data in cache: %s", query, err.Error())
	} else {
		log.Info().
			Str("query", query).
			Msg("Cache set")
	}
}

/*
 * Set TTL for the cache collection's entries
 */
func (d *Database) setCacheTTL() {
	// Drop old index first.
	// Otherwise TTL param won't be updated
	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Cache.Indexes().DropAll(ctx)
	if err != nil {
		// Ignore namespace not found errors
		commandErr, ok := err.(mongo.CommandError)
		if !ok {
			log.Error().Msg("Can't check MongoDB cache indexes drop error: " + err.Error())
		}
		if commandErr.Name != "NamespaceNotFound" {
			log.Error().Msg("Failed to drop cache coll's indexes: " + err.Error())
		}

	} else {
		log.Debug().Msg("Cache coll's old indexes are dropped")
	}

	// Create a new index
	if config.Database.CacheTTL != 0 {
		indexOpts := options.Index().SetExpireAfterSeconds(config.Database.CacheTTL)

		index := mongo.IndexModel{
			Keys: bson.M{
				"ts": 1,
			},
			Options: indexOpts,
		}

		createOpts := options.CreateIndexes()

		_, err = d.Cache.Indexes().CreateOne(ctx, index, createOpts)
		if err != nil {
			log.Error().Msg("Can't create cache coll's index: " + err.Error())
		} else {
			log.Debug().Msg("Cache coll's index is created")
		}
	}
}

/*
 * UI settings
 */

/*
 * Update graph UI settings.
 * Receives an object with all possible settings
 */
func (d *Database) setGraphSettings(opt *GraphSettings) error {
	filter := bson.M{"_id": "graph"}
	update := bson.M{"$set": opt}

	opts := options.UpdateOne().SetUpsert(true)

	ctx, cancel := d.newContext()
	defer cancel()

	_, err := d.Settings.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		log.Error().Msg("Can't update graph UI settings: " + err.Error())
		return err
	}

	return nil
}

/*
 * Get graph UI settings
 */
func (d *Database) getGraphSettings() (*GraphSettings, error) {
	settings := &GraphSettings{}
	filter := bson.M{"_id": "graph"}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Settings.FindOne(ctx, filter).Decode(settings)

	return settings, err
}

/*
 * YAML plugins definitions
 */

/*
 * Update definition
 */
func (d *Database) setDefinition(obj *Definition) error {
	filter := bson.M{"_id": obj.ID}
	update := bson.M{"$set": obj}

	opts := options.UpdateOne().SetUpsert(true)

	ctx, cancel := d.newContext()
	defer cancel()

	_, err := d.Definitions.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		log.Error().Msg("Can't update definition: " + err.Error())
		return err
	}

	return nil
}

/*
 * Get definition by label
 */
func (d *Database) getDefinition(label string) (*Definition, error) {
	definition := &Definition{}
	filter := bson.M{"_id": label}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Definitions.FindOne(ctx, filter).Decode(definition)
	if err != nil {
		return nil, err
	}

	return definition, nil
}

/*
 * Get all definitions names
 */
func (d *Database) getDefinitions() (map[string][]string, error) {
	definitions := map[string][]string{
		"sources":    {},
		"processors": {},
		//"outputs":    {},
	}

	// Find all entries
	ctx, cancel := d.newContext()
	defer cancel()

	cursor, err := d.Definitions.Find(ctx, bson.M{})
	if err != nil {
		return definitions, err
	}
	defer cursor.Close(ctx)

	// Decode results one by one
	for cursor.Next(ctx) {
		result := &Definition{}

		err := cursor.Decode(&result)
		if err != nil {
			return definitions, err
		}

		switch result.Type {
		case "source":
			definitions["sources"] = append(definitions["sources"], result.ID)
		case "processor":
			definitions["processors"] = append(definitions["processors"], result.ID)
		// case "output":
		// 	definitions["outputs"] = append(definitions["outputs"], result.ID)
		default:
			log.Error().Msg("Unknown definition type: " + result.Type)
		}

	}
	if err := cursor.Err(); err != nil {
		return definitions, err
	}

	return definitions, nil
}

/*
 * Delete definition by label
 */
func (d *Database) deleteDefinition(label string) error {
	filter := bson.M{"_id": label}

	ctx, cancel := d.newContext()
	defer cancel()

	res, err := d.Definitions.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		log.Debug().
			Str("id", label).
			Msg("No definitions were deleted")

		return fmt.Errorf("No definitions were deleted")
	}

	return nil
}

/*
 * Get query formatting rules
 */
func (d *Database) getFormats() (*Formats, error) {
	formats := &Formats{}
	filter := bson.M{"_id": "rules"}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Formats.FindOne(ctx, filter).Decode(&formats)
	if err != nil {
		return formats, err
	}

	return formats, nil
}

func (d *Database) getFormatsJSON() (string, error) {
	formats, err := d.getFormats()
	if err != nil {
		return "", err
	}

	var f map[string][]string

	err = yaml.Unmarshal([]byte(formats.Content), &f)
	if err != nil {
		return "", err
	}

	b, err := json.Marshal(f)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

/*
 * Update query YAML formatting rules
 */
func (d *Database) setFormats(content string) error {
	obj := &Formats{
		ID:      "rules",
		Content: content,
	}

	filter := bson.M{"_id": obj.ID}
	update := bson.M{"$set": obj}

	opts := options.UpdateOne().SetUpsert(true)

	ctx, cancel := d.newContext()
	defer cancel()

	_, err := d.Formats.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		log.Error().Msg("Can't update formats: " + err.Error())
		return err
	}

	return nil
}

/*
 * Get nodes styling groups
 */
func (d *Database) getGroups() (string, error) {
	groups := &Groups{}
	filter := bson.M{"_id": "list"}

	ctx, cancel := d.newContext()
	defer cancel()

	err := d.Groups.FindOne(ctx, filter).Decode(&groups)
	if err != nil {
		return "", err
	}

	return groups.Content, nil
}

/*
 * Update nodes styling groups
 */
func (d *Database) setGroups(content string) error {
	obj := &Groups{
		ID:      "list",
		Content: content,
	}

	filter := bson.M{"_id": obj.ID}
	update := bson.M{"$set": obj}

	opts := options.UpdateOne().SetUpsert(true)

	ctx, cancel := d.newContext()
	defer cancel()

	_, err := d.Groups.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		log.Error().Msg("Can't update groups: " + err.Error())
		return err
	}

	return nil
}

/*
 * Create a new context with expiration.
 * Should be used for all database operations
 */
func (d *Database) newContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.Database.Timeout)*time.Second)
	return ctx, cancel
}
