agro-marketplace-api/
├── .env                              # Environment variables
├── .env.example                      # Environment variables template
├── .gitignore                        # Git ignore file
├── Makefile                          # Build and deployment commands
├── README.md                         # Project documentation
├── go.mod                            # Go modules
├── go.sum                            # Go modules checksum
├── main.go                           # Application entry point
│
├── cmd/
│   ├── migrate/
│   │   └── main.go                   # Database migration runner
│   ├── seed/
│   │   └── main.go                   # Database seeder
│   └── worker/
│       └── main.go                   # Background worker service
│
├── config/
│   ├── config.go                     # Configuration struct and loader
│   ├── database.go                   # Database configuration
│   ├── redis.go                      # Redis configuration
│   ├── rabbitmq.go                   # RabbitMQ configuration
│   ├── minio.go                   # Minio storage configuration
│   ├── hashing.go                   # Minio configuration
│   ├── jwt.go                   # Minio configuration
│   └── localization.go               # i18n configuration
│
├── docker/
│   ├── Dockerfile.local              # Local development Dockerfile
│   ├── Dockerfile.prod               # Production Dockerfile
│   ├── docker-compose.local.yml      # Local development compose
│   ├── docker-compose.prod.yml       # Production compose
│   └── nginx/
│       ├── nginx.conf                # Nginx configuration
│       └── sites-available/
│           └── api.conf              # API site configuration
│
├── docs/
│   ├── api/
│   │   └── swagger.yaml              # API documentation
│   ├── database/
│   │   └── erd.md                    # Database ERD
│   └── deployment/
│       └── guide.md                  # Deployment guide
│
├── internal/
│   ├── app/
│   │   ├── server.go                 # HTTP server setup
│   │   ├── routes.go                 # Route definitions
│   │   └── graceful.go               # Graceful shutdown
│   │
│   ├── auth/
│   │   ├── jwt.go                    # JWT token management
│   │   ├── password.go               # Password hashing
│   │   └── middleware.go             # Auth middleware
│   │
│   ├── cache/
│   │   ├── redis.go                  # Redis client
│   │   └── interface.go              # Cache interface
│   │
│   ├── database/
│   │   ├── connection.go             # Database connection
│   │   ├── migrations/               # Database migrations
│   │   │   ├── 001_create_users.sql
│   │   │   ├── 002_create_roles.sql
│   │   │   ├── 003_create_permissions.sql
│   │   │   ├── 004_create_role_permissions.sql
│   │   │   ├── 005_create_user_roles.sql
│   │   │   ├── 006_create_menus.sql
│   │   │   ├── 007_create_menu_permissions.sql
│   │   │   ├── 008_create_categories.sql
│   │   │   ├── 009_create_products.sql
│   │   │   ├── 010_create_orders.sql
│   │   │   └── 011_create_order_items.sql
│   │   └── seeds/                    # Database seeders
│   │       ├── roles.sql
│   │       ├── permissions.sql
│   │       ├── users.sql
│   │       └── menus.sql
│   │
│   ├── delivery/
│   │   ├── http/
│   │   │   ├── handlers/             # HTTP handlers
│   │   │   │   ├── auth_handler.go
│   │   │   │   ├── user_handler.go
│   │   │   │   ├── role_handler.go
│   │   │   │   ├── permission_handler.go
│   │   │   │   ├── menu_handler.go
│   │   │   │   ├── category_handler.go
│   │   │   │   ├── product_handler.go
│   │   │   │   ├── order_handler.go
│   │   │   │   ├── report_handler.go
│   │   │   │   └── file_handler.go
│   │   │   ├── middleware/            # HTTP middlewares
│   │   │   │   ├── auth.go
│   │   │   │   ├── cors.go
│   │   │   │   ├── compression.go
│   │   │   │   ├── security.go
│   │   │   │   ├── rate_limiter.go
│   │   │   │   ├── validation.go
│   │   │   │   ├── logger.go
│   │   │   │   ├── recovery.go
│   │   │   │   └── localization.go
│   │   │   ├── requests/              # Request DTOs
│   │   │   │   ├── auth_request.go
│   │   │   │   ├── user_request.go
│   │   │   │   ├── role_request.go
│   │   │   │   ├── permission_request.go
│   │   │   │   ├── menu_request.go
│   │   │   │   ├── category_request.go
│   │   │   │   ├── product_request.go
│   │   │   │   └── order_request.go
│   │   │   └── responses/             # Response DTOs
│   │   │       ├── auth_response.go
│   │   │       ├── user_response.go
│   │   │       ├── role_response.go
│   │   │       ├── permission_response.go
│   │   │       ├── menu_response.go
│   │   │       ├── category_response.go
│   │   │       ├── product_response.go
│   │   │       └── order_response.go
│   │   │
│   │   └── queue/
│   │       ├── handlers/              # Queue handlers
│   │       │   ├── email_handler.go
│   │       │   ├── notification_handler.go
│   │       │   └── report_handler.go
│   │       └── jobs/                  # Job definitions
│   │           ├── email_job.go
│   │           ├── notification_job.go
│   │           └── report_job.go
│   │
│   ├── domain/
│   │   ├── entities/                  # Domain entities
│   │   │   ├── user.go
│   │   │   ├── role.go
│   │   │   ├── permission.go
│   │   │   ├── menu.go
│   │   │   ├── category.go
│   │   │   ├── product.go
│   │   │   ├── order.go
│   │   │   └── order_item.go
│   │   │
│   │   ├── repositories/              # Repository interfaces
│   │   │   ├── user_repository.go
│   │   │   ├── role_repository.go
│   │   │   ├── permission_repository.go
│   │   │   ├── menu_repository.go
│   │   │   ├── category_repository.go
│   │   │   ├── product_repository.go
│   │   │   └── order_repository.go
│   │   │
│   │   └── services/                  # Service interfaces
│   │       ├── auth_service.go
│   │       ├── user_service.go
│   │       ├── role_service.go
│   │       ├── permission_service.go
│   │       ├── menu_service.go
│   │       ├── category_service.go
│   │       ├── product_service.go
│   │       ├── order_service.go
│   │       ├── file_service.go
│   │       ├── email_service.go
│   │       └── report_service.go
│   │
│   ├── infrastructure/
│   │   ├── persistence/               # Repository implementations
│   │   │   ├── postgres/
│   │   │   │   ├── user_repository.go
│   │   │   │   ├── role_repository.go
│   │   │   │   ├── permission_repository.go
│   │   │   │   ├── menu_repository.go
│   │   │   │   ├── category_repository.go
│   │   │   │   ├── product_repository.go
│   │   │   │   └── order_repository.go
│   │   │   └── base_repository.go     # Base repository with common methods
│   │   │
│   │   ├── external/                  # External service clients
│   │   │   ├── email/
│   │   │   │   └── smtp_client.go
│   │   │   ├── storage/
│   │   │   │   └── minio_client.go
│   │   │   └── notification/
│   │   │       └── fcm_client.go
│   │   │
│   │   └── queue/
│   │       ├── rabbitmq/
│   │       │   ├── connection.go
│   │       │   ├── publisher.go
│   │       │   └── consumer.go
│   │       └── interface.go           # Queue interface
│   │
│   ├── usecases/                      # Service implementations
│   │   ├── auth_service.go
│   │   ├── user_service.go
│   │   ├── role_service.go
│   │   ├── permission_service.go
│   │   ├── menu_service.go
│   │   ├── category_service.go
│   │   ├── product_service.go
│   │   ├── order_service.go
│   │   ├── file_service.go
│   │   ├── email_service.go
│   │   └── report_service.go
│   │
│   └── utils/
│       ├── constants/                 # Application constants
│       │   ├── roles.go
│       │   ├── permissions.go
│       │   ├── status_codes.go
│       │   └── messages.go
│       ├── errors/                    # Custom error types
│       │   ├── app_error.go
│       │   ├── validation_error.go
│       │   └── not_found_error.go
│       ├── helpers/                   # Helper functions
│       │   ├── response.go            # JSON response helpers
│       │   ├── pagination.go          # Pagination helpers
│       │   ├── validation.go          # Validation helpers
│       │   ├── file.go                # File handling helpers
│       │   ├── excel.go               # Excel generation helpers
│       │   ├── pdf.go                 # PDF generation helpers
│       │   ├── captcha.go             # Captcha helpers
│       │   └── crypto.go              # Cryptography helpers
│       ├── logger/
│       │   └── logger.go              # Logrus configuration
│       └── validator/
│           ├── custom_validators.go   # Custom validation rules
│           └── translations.go        # Validation message translations
│
├── locales/                           # i18n translation files
│   ├── en/
│   │   ├── messages.json
│   │   ├── validation.json
│   │   └── errors.json
│   ├── id/
│   │   ├── messages.json
│   │   ├── validation.json
│   │   └── errors.json
│   └── default.json
│
├── monitoring/
│   ├── prometheus/
│   │   └── prometheus.yml
│   └── grafana/
│       ├── dashboards/
│       │   ├── api-dashboard.json
│       │   └── system-dashboard.json
│       └── provisioning/
│           ├── dashboards/
│           │   └── dashboard.yml
│           └── datasources/
│               └── prometheus.yml
│
├── scripts/
│   ├── build.sh                      # Build script
│   ├── deploy.sh                     # Deployment script
│   ├── test.sh                       # Test runner script
│   └── migrate.sh                    # Migration script
│
├── storage/
│   ├── app/
│   │   ├── public/                   # Public files
│   │   └── private/                  # Private files
│   ├── logs/                         # Application logs
│   └── temp/                         # Temporary files
│
├── tests/
│   ├── integration/                  # Integration tests
│   │   ├── auth_test.go
│   │   ├── user_test.go
│   │   ├── role_test.go
│   │   ├── permission_test.go
│   │   ├── menu_test.go
│   │   ├── category_test.go
│   │   ├── product_test.go
│   │   └── order_test.go
│   ├── unit/                         # Unit tests
│   │   ├── services/
│   │   │   ├── auth_service_test.go
│   │   │   ├── user_service_test.go
│   │   │   ├── role_service_test.go
│   │   │   ├── permission_service_test.go
│   │   │   ├── menu_service_test.go
│   │   │   ├── category_service_test.go
│   │   │   ├── product_service_test.go
│   │   │   └── order_service_test.go
│   │   └── repositories/
│   │       ├── user_repository_test.go
│   │       ├── role_repository_test.go
│   │       ├── permission_repository_test.go
│   │       ├── menu_repository_test.go
│   │       ├── category_repository_test.go
│   │       ├── product_repository_test.go
│   │       └── order_repository_test.go
│   ├── mocks/                        # Test mocks
│   │   ├── repositories/
│   │   └── services/
│   └── fixtures/                     # Test data fixtures
│       ├── users.json
│       ├── roles.json
│       ├── permissions.json
│       ├── menus.json
│       ├── categories.json
│       ├── products.json
│       └── orders.json
│
└── vendor/                           # Go vendor directory (optional)