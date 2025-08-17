package main

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

// consider this as film all availabe to search while booking
var filmStore = map[string]bool{
	"film1": true,
	"film2": true,
	"film3": true,
	"film4": true,
	"film5": true,
	"film6": true,
	"film7": true,
	"film8": true,
	"film9": true,
	"film10": true,
}

func TestBF(ctx context.Context, client *redis.Client, bloomKey string, testFilm string){
	res, err := client.BFExists(ctx, bloomKey,testFilm).Result()
	if err != nil{
		log.Printf("Failed to check %s in Bloom filter: %v", testFilm, err)
		return;
	}
	if res {
		// might exists or might not
		// now you can make a DB call to verify this and if exits then give the desired output.
		// fmt.Printf("%s might exist in the Bloom filter\n", testFilm)
		if filmStore[testFilm] {
			fmt.Printf("%s exists in the Bloom filter and is in filmStore (true positive)\n", testFilm)
		} else {
			fmt.Printf("%s might exist in the Bloom filter but is NOT in filmStore (FALSE POSITIVE)\n", testFilm)
		}
	} else {
		// DB call saved, BF zero means 100% it is not present... so not DB search(further network call)
		fmt.Printf("%s does not exist in the Bloom filter\n", testFilm)
	}

	fmt.Println("Bloom filter searched completed successfully")
}

func AddToBloomFilter(ctx context.Context, client *redis.Client, bloomKey string) error{
	for film := range filmStore{
		if err := client.BFAdd(ctx, bloomKey, film).Err(); err != nil{
			log.Printf("Failed to add %s to Bloom filter: %v", film, err)
			continue
		}
		fmt.Printf("added %s to Bloom filter\n", film)
	}
	fmt.Println("added all the elements to the bloom")
	return  nil;
}

func InitializeBloomFilter(ctx context.Context, client *redis.Client, bloomKey string, errorRate float64, capacity int64) error{
	res, err := client.Exists(ctx, bloomKey).Result();
	if err != nil{
		log.Fatalf("failed to check if key exists: %v", err)
	}
	if res == 0{
		if err := client.BFReserve(ctx, bloomKey, errorRate, capacity).Err(); err != nil{
			log.Fatalf("failed to create Bloom filter: %v", err)
		}
		fmt.Printf("succesfully initalized bloom filter: %v", bloomKey)
	}
	if res == 1{
		fmt.Printf("bloom filter already initalized with the key: %v", bloomKey);
	}
	return nil;
}

func RedisInit(ctx context.Context) (*redis.Client, error){
	Client := redis.NewClient(&redis.Options{
		Addr:	  "localhost:6379",
        Password: "", // No password set
        DB:		  0,  // Use default DB
        Protocol: 2,  // Connection protocol
	})

	if err := Client.Ping(ctx).Err(); err != nil{
		log.Fatalf("Failed to connect to Redis: %v. Ensure Redis is running on localhost:6379.", err);
		return nil, err;
	} 
	log.Println("Redis connection successful")
	return Client,nil;
}

func main(){
	ctx := context.Background()
	redisClient, err := RedisInit(ctx); 
	if err != nil{
		log.Fatal(err.Error())
	}
	defer redisClient.Close()

	bloomKey := "film_bf"
	// once initalized you can comment this
	if err := InitializeBloomFilter(ctx, redisClient, bloomKey, 0.01, 20); err != nil {
		log.Fatal(err.Error())
	}
	
	// once added to BF you can comment this
	if err := AddToBloomFilter(ctx, redisClient, bloomKey); err != nil{
		log.Fatal(err.Error())
	}

	// testFilm := "film15" // test film
	// TestBF(ctx, redisClient, bloomKey, testFilm)

	testFilms := []string{"film1", "film15", "film11", "film12", "film13", "film14", "film16", "film17", "film18", "film19", "film20",}
	for _, testFilm := range testFilms {
		TestBF(ctx, redisClient, bloomKey, testFilm)
	}

	fmt.Println("all working")
}