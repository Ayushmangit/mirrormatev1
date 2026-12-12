// Command seed fills the database with a deterministic, realistic dataset.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/env"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	companyCount = 40
	baseYear     = 2026
)

type company struct {
	name         string
	website      string
	industry     string
	size         string
	headquarters string
	description  string
}

var companies = []company{
	{"Google", "https://google.com", "Technology", "10000+", "Mountain View, USA", "Technology company specializing in search, cloud and AI."},
	{"Microsoft", "https://microsoft.com", "Technology", "10000+", "Redmond, USA", "Software, cloud computing and enterprise technology."},
	{"Amazon", "https://amazon.com", "E-commerce", "10000+", "Seattle, USA", "Global e-commerce and cloud computing company."},
	{"Meta", "https://meta.com", "Technology", "10000+", "Menlo Park, USA", "Social technology and digital communication platforms."},
	{"Apple", "https://apple.com", "Consumer Electronics", "10000+", "Cupertino, USA", "Consumer electronics, software and services."},
	{"Netflix", "https://netflix.com", "Entertainment", "5000-10000", "Los Gatos, USA", "Global streaming and entertainment company."},
	{"Adobe", "https://adobe.com", "Software", "10000+", "San Jose, USA", "Creative software and digital experience solutions."},
	{"Salesforce", "https://salesforce.com", "Software", "10000+", "San Francisco, USA", "Enterprise CRM and cloud software."},
	{"Oracle", "https://oracle.com", "Technology", "10000+", "Austin, USA", "Database, cloud infrastructure and enterprise software."},
	{"IBM", "https://ibm.com", "Technology", "10000+", "Armonk, USA", "Enterprise technology, consulting and AI."},
	{"NVIDIA", "https://nvidia.com", "Semiconductors", "10000+", "Santa Clara, USA", "GPU computing and artificial intelligence."},
	{"Intel", "https://intel.com", "Semiconductors", "10000+", "Santa Clara, USA", "Semiconductor manufacturing and computing technology."},
	{"Uber", "https://uber.com", "Transportation", "10000+", "San Francisco, USA", "Mobility, delivery and transportation technology."},
	{"Airbnb", "https://airbnb.com", "Travel", "5000-10000", "San Francisco, USA", "Global accommodation and travel marketplace."},
	{"Spotify", "https://spotify.com", "Entertainment", "5000-10000", "Stockholm, Sweden", "Digital music and audio streaming platform."},
	{"LinkedIn", "https://linkedin.com", "Social Networking", "10000+", "Sunnyvale, USA", "Professional networking and career platform."},
	{"OpenAI", "https://openai.com", "Artificial Intelligence", "1000-5000", "San Francisco, USA", "Artificial intelligence research and deployment."},
	{"Atlassian", "https://atlassian.com", "Software", "10000+", "Sydney, Australia", "Collaboration and software development tools."},
	{"Stripe", "https://stripe.com", "Fintech", "5000-10000", "San Francisco, USA", "Financial infrastructure and payment processing."},
	{"PayPal", "https://paypal.com", "Fintech", "10000+", "San Jose, USA", "Digital payments and financial services."},
	{"Flipkart", "https://flipkart.com", "E-commerce", "10000+", "Bengaluru, India", "Indian e-commerce marketplace."},
	{"Razorpay", "https://razorpay.com", "Fintech", "1000-5000", "Bengaluru, India", "Payments and financial infrastructure."},
	{"PhonePe", "https://phonepe.com", "Fintech", "5000-10000", "Bengaluru, India", "Digital payments and financial services."},
	{"Zomato", "https://zomato.com", "Food Technology", "5000-10000", "Gurugram, India", "Food discovery and delivery platform."},
	{"Swiggy", "https://swiggy.com", "Food Technology", "5000-10000", "Bengaluru, India", "Online food delivery and convenience platform."},
	{"Infosys", "https://infosys.com", "IT Services", "10000+", "Bengaluru, India", "IT consulting and digital transformation services."},
	{"TCS", "https://tcs.com", "IT Services", "10000+", "Mumbai, India", "Global IT services and consulting company."},
	{"Wipro", "https://wipro.com", "IT Services", "10000+", "Bengaluru, India", "IT consulting and technology services."},
	{"HCLTech", "https://hcltech.com", "IT Services", "10000+", "Noida, India", "Enterprise technology and engineering services."},
	{"Tech Mahindra", "https://techmahindra.com", "IT Services", "10000+", "Pune, India", "Digital transformation and IT consulting."},
	{"Zoho", "https://zoho.com", "Software", "5000-10000", "Chennai, India", "Business software and productivity applications."},
	{"Freshworks", "https://freshworks.com", "Software", "1000-5000", "San Mateo, USA", "Customer and employee experience software."},
	{"Postman", "https://postman.com", "Software", "1000-5000", "San Francisco, USA", "API development and collaboration platform."},
	{"Cloudflare", "https://cloudflare.com", "Cloud Computing", "5000-10000", "San Francisco, USA", "Internet infrastructure and security."},
	{"Datadog", "https://datadoghq.com", "Software", "5000-10000", "New York, USA", "Cloud monitoring and observability."},
	{"GitLab", "https://gitlab.com", "Software", "1000-5000", "Remote", "DevOps and software development platform."},
	{"GitHub", "https://github.com", "Software", "1000-5000", "San Francisco, USA", "Developer collaboration and code hosting."},
	{"Twilio", "https://twilio.com", "Cloud Communications", "5000-10000", "San Francisco, USA", "Cloud communications and messaging APIs."},
	{"SAP", "https://sap.com", "Enterprise Software", "10000+", "Walldorf, Germany", "Enterprise resource planning and business software."},
	{"Samsung", "https://samsung.com", "Consumer Electronics", "10000+", "Seoul, South Korea", "Consumer electronics and semiconductor technology."},
}

var (
	locations = []string{
		"Bengaluru", "Hyderabad", "Mumbai", "Pune",
		"Delhi", "Gurugram", "Noida", "Chennai",
		"Kolkata", "Jaipur", "Ahmedabad", "Indore",
		"Meerut", "Lucknow", "Kochi", "Remote",
	}

	skillGroups = [][]string{
		{"Go", "PostgreSQL", "Redis", "Docker", "Kubernetes", "REST APIs", "Microservices"},
		{"Java", "Spring Boot", "MySQL", "Hibernate", "Maven", "Kafka"},
		{"Python", "Django", "FastAPI", "Pandas", "NumPy", "Machine Learning"},
		{"JavaScript", "TypeScript", "React", "Node.js", "Next.js", "HTML", "CSS"},
		{"C++", "C", "Linux", "Data Structures", "Algorithms", "System Design"},
		{"AWS", "Azure", "GCP", "Terraform", "CI/CD", "Jenkins", "Git"},
		{"Figma", "UI Design", "UX Research", "Prototyping", "Adobe XD"},
		{"SQL", "Power BI", "Tableau", "Excel", "Data Analysis", "Statistics"},
		{"Cybersecurity", "Networking", "Linux", "Penetration Testing", "OWASP"},
		{"Project Management", "Agile", "Scrum", "Communication", "Leadership"},
		{"Swift", "Kotlin", "Flutter", "React Native", "Android Development"},
		{"TensorFlow", "PyTorch", "Deep Learning", "NLP", "Computer Vision"},
	}

	languages = []string{
		"English", "Hindi", "Bengali", "Tamil", "Telugu",
		"Marathi", "Gujarati", "Kannada", "Malayalam",
		"Punjabi", "French", "German", "Spanish", "Japanese",
	}

	degrees = []string{
		"B.Tech", "B.E.", "B.Sc", "BCA", "MCA",
		"M.Tech", "M.Sc", "MBA", "BBA", "B.Com",
	}

	fields = []string{
		"Computer Science", "Information Technology",
		"Software Engineering", "Data Science",
		"Artificial Intelligence", "Electronics",
		"Mechanical Engineering", "Business Administration",
		"Finance", "Mathematics", "Statistics",
		"Electrical Engineering",
	}

	institutions = []string{
		"IIT Delhi", "IIT Bombay", "IIT Kanpur",
		"IIT Madras", "IIT Roorkee", "IIT Hyderabad",
		"NIT Trichy", "NIT Warangal", "NIT Surathkal",
		"Delhi University", "University of Mumbai",
		"Anna University", "BITS Pilani",
		"VIT University", "Manipal University",
		"Amity University", "SRM University",
		"Jadavpur University", "AKTU",
		"Christ University", "University of Pune",
	}

	jobTitles = []string{
		"Software Engineer", "Backend Developer",
		"Frontend Developer", "Full Stack Developer",
		"DevOps Engineer", "Data Analyst",
		"Data Scientist", "Machine Learning Engineer",
		"Product Manager", "UI/UX Designer",
		"QA Engineer", "Mobile Application Developer",
		"Cloud Engineer", "System Administrator",
		"Business Analyst", "Technical Lead",
		"Software Engineering Intern",
		"Associate Software Engineer",
		"Database Administrator", "Security Engineer",
	}

	employmentTypes = []string{
		"full_time", "part_time", "contract",
		"internship", "freelance",
	}
)

func main() {
	users := flag.Int("users", 100_000, "how many users to create")
	seed := flag.Uint64("seed", 1, "the same seed always builds the same graph")
	flag.Parse()

	if err := run(context.Background(), *users, *seed); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func load(
	ctx context.Context,
	conn *pgx.Conn,
	table string,
	cols []string,
	src pgx.CopyFromSource,
) error {
	start := time.Now()

	n, err := conn.CopyFrom(ctx, pgx.Identifier{table}, cols, src)
	if err != nil {
		return fmt.Errorf("copy %s: %w", table, err)
	}

	fmt.Printf("%-28s %10d rows %6.1fs\n",
		table, n, time.Since(start).Seconds())

	return nil
}

func randomItem[T any](r *rand.Rand, items []T) T {
	return items[r.IntN(len(items))]
}

func randomSubset(r *rand.Rand, items []string, min, max int) []string {
	count := min + r.IntN(max-min+1)
	if count > len(items) {
		count = len(items)
	}

	indices := r.Perm(len(items))
	result := make([]string, count)

	for i := range count {
		result[i] = items[indices[i]]
	}

	return result
}

func randomSkills(r *rand.Rand) []string {
	group := randomItem(r, skillGroups)
	return randomSubset(r, group, 3, len(group))
}

func randomLanguages(r *rand.Rand) []string {
	return randomSubset(r, languages, 1, 4)
}

func seedCompanies(ctx context.Context, conn *pgx.Conn) error {
	return load(
		ctx,
		conn,
		"companies",
		[]string{
			"name",
			"website",
			"industry",
			"company_size",
			"headquarters",
			"description",
		},
		pgx.CopyFromSlice(len(companies), func(i int) ([]any, error) {
			c := companies[i]

			return []any{
				c.name,
				c.website,
				c.industry,
				c.size,
				c.headquarters,
				c.description,
			}, nil
		}),
	)
}

func seedCareerPreferences(
	ctx context.Context,
	conn *pgx.Conn,
	users int,
	r *rand.Rand,
) error {
	availability := []string{
		"1_month",
		"2_months",
		"3_months",
		"more_than_3_months",
	}

	return load(
		ctx,
		conn,
		"user_career_preferences",
		[]string{
			"user_id",
			"looking_for",
			"availability_to_work",
			"preferred_location",
		},
		pgx.CopyFromSlice(users, func(i int) ([]any, error) {
			lookingFor := []string{"jobs"}

			if r.IntN(100) < 30 {
				lookingFor = []string{"internships"}
			} else if r.IntN(100) < 25 {
				lookingFor = []string{"jobs", "internships"}
			}

			return []any{
				int64(i + 1),
				lookingFor,
				randomItem(r, availability),
				randomSubset(r, locations, 1, 4),
			}, nil
		}),
	)
}

func seedSkills(
	ctx context.Context,
	conn *pgx.Conn,
	users int,
	r *rand.Rand,
) error {
	return load(
		ctx,
		conn,
		"skills",
		[]string{"user_id", "skills", "language"},
		pgx.CopyFromSlice(users, func(i int) ([]any, error) {
			return []any{
				int64(i + 1),
				randomSkills(r),
				randomLanguages(r),
			}, nil
		}),
	)
}

func seedEducations(
	ctx context.Context,
	conn *pgx.Conn,
	users int,
	r *rand.Rand,
) error {
	userID := 0
	remaining := 0

	type educationKey struct {
		institution string
		degree      string
		field       string
		startYear   int
	}

	seen := make(map[educationKey]struct{})

	return load(
		ctx,
		conn,
		"educations",
		[]string{
			"user_id",
			"institution",
			"degree",
			"field_of_study",
			"start_date",
			"end_date",
		},
		pgx.CopyFromFunc(func() ([]any, error) {
			if remaining == 0 {
				userID++
				if userID > users {
					return nil, nil
				}

				remaining = 1
				if r.IntN(100) < 25 {
					remaining = 2
				}

				clear(seen)
			}

			for {
				startYear := 2005 + r.IntN(baseYear-2005-2)

				institution := randomItem(r, institutions)
				degree := randomItem(r, degrees)
				field := randomItem(r, fields)

				key := educationKey{
					institution: institution,
					degree:      degree,
					field:       field,
					startYear:   startYear,
				}

				if _, exists := seen[key]; exists {
					continue
				}

				seen[key] = struct{}{}
				remaining--

				start := time.Date(
					startYear, time.January, 1,
					0, 0, 0, 0, time.UTC,
				)

				var end any
				if r.IntN(100) >= 8 {
					duration := 3 + r.IntN(2)
					end = time.Date(
						startYear+duration, time.June, 1,
						0, 0, 0, 0, time.UTC,
					)
				}

				return []any{
					int64(userID),
					institution,
					degree,
					field,
					start,
					end,
				}, nil
			}
		}),
	)
}

func seedEmployments(
	ctx context.Context,
	conn *pgx.Conn,
	users int,
	r *rand.Rand,
) error {
	userID := 0
	remaining := 0

	return load(
		ctx,
		conn,
		"employments",
		[]string{
			"user_id",
			"company_id",
			"job_title",
			"employment_type",
			"location",
			"start_date",
			"end_date",
			"description",
		},
		pgx.CopyFromFunc(func() ([]any, error) {
			if remaining == 0 {
				userID++
				if userID > users {
					return nil, nil
				}

				remaining = 1
				if r.IntN(100) < 35 {
					remaining = 2
				}
			}

			remaining--

			startYear := 2015 + r.IntN(baseYear-2015+1)
			startMonth := time.Month(1 + r.IntN(12))

			start := time.Date(
				startYear,
				startMonth,
				1,
				0, 0, 0, 0,
				time.UTC,
			)

			var end any
			if r.IntN(100) < 65 {
				duration := 1 + r.IntN(5)
				end = start.AddDate(duration, 0, 0)
			}

			title := randomItem(r, jobTitles)
			employmentType := randomItem(r, employmentTypes)

			return []any{
				int64(userID),
				int64(1 + r.IntN(companyCount)),
				title,
				employmentType,
				randomItem(r, locations),
				start,
				end,
				fmt.Sprintf(
					"Worked as %s, contributing to product development, collaboration and engineering initiatives.",
					title,
				),
			}, nil
		}),
	)
}

func run(ctx context.Context, users int, seed uint64) error {
	if users < 1000 {
		return errors.New("--users must be at least 1000")
	}

	if len(companies) != companyCount {
		return fmt.Errorf(
			"company catalog has %d entries, expected %d",
			len(companies),
			companyCount,
		)
	}

	url := env.GetString(
		"DB_ADDR",
		"postgres://admin:adminpassword@localhost:5433/mirrormate?sslmode=disable",
	)

	if url == "" {
		return errors.New("DB_ADDR is not set")
	}

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer conn.Close(ctx)

	// Reset every seeded table and all identity sequences.
	if _, err := conn.Exec(ctx, `
		TRUNCATE TABLE
			jobs,
			employments,
			educations,
			skills,
			user_career_preferences,
			companies,
			follows,
			posts,
			users
		RESTART IDENTITY;
	`); err != nil {
		return fmt.Errorf("truncate tables: %w", err)
	}

	// Keep the existing foreign-key bypass behavior.
	if _, err := conn.Exec(ctx, `SET session_replication_role = replica`); err != nil {
		return fmt.Errorf("set replication role: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.Background(),
			`SET session_replication_role = origin`)
	}()

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("12345678"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	// Original social graph RNG. Do not consume it for profile data.
	r := rand.New(rand.NewPCG(seed, 0))
	big := rand.NewZipf(r, 1.2, 5, uint64(users-1))

	pick := func() int64 {
		if r.IntN(5) == 0 {
			return int64(big.Uint64()) + 1
		}
		return r.Int64N(int64(users)) + 1
	}

	// Separate RNG keeps the existing follows and posts deterministic.
	profileR := rand.New(rand.NewPCG(
		seed^0x9e3779b97f4a7c15,
		0x6a09e667f3bcc909,
	))

	// 1. Users
	if err := load(
		ctx,
		conn,
		"users",
		[]string{"handle", "email", "password"},
		pgx.CopyFromSlice(users, func(i int) ([]any, error) {
			return []any{
				fmt.Sprintf("user%d", i+1),
				fmt.Sprintf("user%d@example.com", i+1),
				passwordHash,
			}, nil
		}),
	); err != nil {
		return err
	}

	// 2. Companies
	if err := seedCompanies(ctx, conn); err != nil {
		return err
	}

	// 3. Original follows generation — unchanged.
	follower, left := int64(0), 0
	seen := map[int64]bool{}

	if err := load(
		ctx,
		conn,
		"follows",
		[]string{"follower_id", "followee_id"},
		pgx.CopyFromFunc(func() ([]any, error) {
			if left == 0 {
				follower++
				if follower > int64(users) {
					return nil, nil
				}

				left = 10 + int(190*math.Pow(r.Float64(), 4))
				clear(seen)
			}

			for {
				id := pick()
				if id != follower && !seen[id] {
					seen[id] = true
					left--
					return []any{follower, id}, nil
				}
			}
		}),
	); err != nil {
		return err
	}

	// 4. Original follower count calculation.
	if _, err := conn.Exec(ctx, `
		UPDATE users u
		SET followers_count = c.n
		FROM (
			SELECT followee_id, COUNT(*)::integer AS n
			FROM follows
			GROUP BY followee_id
		) c
		WHERE u.id = c.followee_id
	`); err != nil {
		return fmt.Errorf("update follower counts: %w", err)
	}

	// 5. Original posts generation — unchanged.
	first := time.Date(
		2026, 1, 1,
		0, 0, 0, 0,
		time.UTC,
	)

	if err := load(
		ctx,
		conn,
		"posts",
		[]string{"user_id", "body", "created_at"},
		pgx.CopyFromSlice(20*users, func(i int) ([]any, error) {
			author := pick()
			body := fmt.Sprintf("post %d, by user%d", i+1, author)

			return []any{
				author,
				body,
				first.Add(time.Duration(i) * time.Second),
			}, nil
		}),
	); err != nil {
		return err
	}

	// 6. Career preferences
	if err := seedCareerPreferences(
		ctx, conn, users, profileR,
	); err != nil {
		return err
	}

	// 7. Skills and languages
	if err := seedSkills(
		ctx, conn, users, profileR,
	); err != nil {
		return err
	}

	// 8. Education
	if err := seedEducations(
		ctx, conn, users, profileR,
	); err != nil {
		return err
	}

	// 9. Employment
	if err := seedEmployments(
		ctx, conn, users, profileR,
	); err != nil {
		return err
	}

	// Refresh statistics after all bulk loads.
	if _, err := conn.Exec(ctx, `RESET session_replication_role`); err != nil {
		return fmt.Errorf("reset replication role: %w", err)
	}

	if _, err := conn.Exec(ctx, `VACUUM ANALYZE`); err != nil {
		return fmt.Errorf("vacuum analyze: %w", err)
	}

	fmt.Println("\nDatabase seeding completed successfully.")
	return nil
}
