package main

import (
	"fmt"
	"log"
	"mzansi-news/internal/database"
	"mzansi-news/internal/models"
	"mzansi-news/internal/services"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Initialize database
	db, err := database.Initialize("./mzansi_news.db")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize services
	userService := services.NewUserService(db)
	categoryService := services.NewCategoryService(db)
	tagService := services.NewTagService(db)
	postService := services.NewPostService(db)

	// Create sample categories
	categories := []string{"Politics", "Sports", "Business", "Technology", "Health", "Education"}
	for _, catName := range categories {
		_, err := categoryService.CreateCategory(models.CategoryCreateRequest{
			Name:        catName,
			Description: fmt.Sprintf("News and articles about %s in South Africa", catName),
		})
		if err != nil {
			fmt.Printf("Category %s might already exist: %v\n", catName, err)
		}
	}

	// Create sample tags
	tags := []string{"southafrica", "news", "breaking", "local", "national", "politics", "sports", "business", "tech"}
	for _, tagName := range tags {
		_, err := tagService.CreateTag(models.TagCreateRequest{
			Name: tagName,
		})
		if err != nil {
			fmt.Printf("Tag %s might already exist: %v\n", tagName, err)
		}
	}

	// Create a sample admin user
	adminUser, err := userService.CreateUser(models.UserCreateRequest{
		Username:  "admin",
		Email:     "admin@mzansinews.co.za",
		Password:  "admin123",
		FirstName: "Admin",
		LastName:  "User",
	})
	if err != nil {
		fmt.Printf("Admin user might already exist: %v\n", err)
	} else {
		fmt.Printf("Created admin user: %s\n", adminUser.Username)
	}

	// Get categories and tags for posts
	cats, _ := categoryService.GetCategories()
	tagsList, _ := tagService.GetTags()

	// Create sample blog posts
	samplePosts := []struct {
		title   string
		content string
		excerpt string
		category string
		tags    []string
	}{
		{
			title:   "South African Economy Shows Strong Recovery Signs",
			content: "The South African economy is showing promising signs of recovery as key economic indicators point to positive growth. The latest data from the Reserve Bank indicates that inflation is stabilizing and unemployment rates are beginning to decline. This comes as welcome news for businesses and consumers across the country who have been navigating challenging economic conditions.",
			excerpt: "The South African economy is showing promising signs of recovery as key economic indicators point to positive growth.",
			category: "Business",
			tags:    []string{"business", "economy", "southafrica"},
		},
		{
			title:   "Springboks Prepare for Upcoming Rugby Championship",
			content: "The South African national rugby team, the Springboks, are intensifying their training regime ahead of the upcoming Rugby Championship. Coach Jacques Nienaber has announced a strong squad that includes both experienced players and exciting new talent. The team is focused on building on their recent successes and maintaining their position as one of the world's top rugby nations.",
			excerpt: "The Springboks are intensifying their training regime ahead of the upcoming Rugby Championship with a strong squad.",
			category: "Sports",
			tags:    []string{"sports", "rugby", "springboks", "southafrica"},
		},
		{
			title:   "New Technology Hub Opens in Cape Town",
			content: "A state-of-the-art technology hub has officially opened in Cape Town, providing a collaborative space for local tech startups and entrepreneurs. The hub features modern facilities, high-speed internet, and mentorship programs designed to support the growing tech ecosystem in South Africa. This development is expected to create hundreds of jobs and attract international tech companies to the region.",
			excerpt: "A new technology hub in Cape Town is set to boost the local tech ecosystem and create hundreds of jobs.",
			category: "Technology",
			tags:    []string{"technology", "startups", "capetown", "innovation"},
		},
		{
			title:   "Parliament Debates New Education Reform Bill",
			content: "Members of Parliament are engaged in heated debates over the proposed new education reform bill that aims to improve school infrastructure and teacher training across South Africa. The bill includes provisions for increased funding for rural schools, better teacher salaries, and modernized curriculum standards. Education stakeholders are closely watching the proceedings as the bill could significantly impact the future of South African education.",
			excerpt: "Parliament is debating a new education reform bill that could significantly impact South African schools.",
			category: "Education",
			tags:    []string{"education", "politics", "reform", "schools"},
		},
		{
			title:   "Wildlife Conservation Efforts Show Positive Results",
			content: "Recent conservation efforts in South African national parks are showing encouraging results for endangered species. The Kruger National Park has reported an increase in rhino populations, while anti-poaching initiatives have led to a significant reduction in wildlife crime. These positive developments are attributed to increased funding, better technology, and stronger community involvement in conservation efforts.",
			excerpt: "Conservation efforts in South African national parks are showing positive results for endangered species.",
			category: "Health",
			tags:    []string{"conservation", "wildlife", "environment", "nationalparks"},
		},
	}

	// Get category and tag IDs
	categoryMap := make(map[string]int)
	for _, cat := range cats {
		categoryMap[cat.Name] = cat.ID
	}

	tagMap := make(map[string]int)
	for _, tag := range tagsList {
		tagMap[tag.Name] = tag.ID
	}

	// Create posts
	for _, postData := range samplePosts {
		// Find category ID
		categoryID := categoryMap[postData.category]
		
		// Find tag IDs
		var tagIDs []int
		for _, tagName := range postData.tags {
			if tagID, exists := tagMap[tagName]; exists {
				tagIDs = append(tagIDs, tagID)
			}
		}

		// Create post
		post, err := postService.CreatePost(models.PostCreateRequest{
			Title:      postData.title,
			Content:    postData.content,
			Excerpt:    postData.excerpt,
			CategoryID: &categoryID,
			Tags:       tagIDs,
			Status:     "published",
		}, 1) // Use admin user ID

		if err != nil {
			fmt.Printf("Error creating post '%s': %v\n", postData.title, err)
		} else {
			fmt.Printf("Created post: %s\n", post.Title)
		}
	}

	fmt.Println("Sample data seeding completed!")
}
