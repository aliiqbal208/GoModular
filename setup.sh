#!/bin/bash

# GoModular Setup Script
# This script automates the complete setup process for the Go Modular Monolith starter

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions
print_header() {
    echo -e "\n${BLUE}========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}========================================${NC}\n"
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
}

print_info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
check_prerequisites() {
    print_header "Checking Prerequisites"
    
    local missing_deps=()
    
    # Check Go
    if command_exists go; then
        GO_VERSION=$(go version | awk '{print $3}')
        print_success "Go is installed: $GO_VERSION"
    else
        print_error "Go is not installed"
        missing_deps+=("go")
    fi
    
    # Check Docker (optional)
    if command_exists docker; then
        print_success "Docker is installed"
        DOCKER_AVAILABLE=true
    else
        print_warning "Docker is not installed (optional)"
        DOCKER_AVAILABLE=false
    fi
    
    # Check Docker Compose (optional)
    if command_exists docker-compose || docker compose version >/dev/null 2>&1; then
        print_success "Docker Compose is available"
        DOCKER_COMPOSE_AVAILABLE=true
    else
        print_warning "Docker Compose is not available (optional)"
        DOCKER_COMPOSE_AVAILABLE=false
    fi
    
    # Check PostgreSQL client (optional)
    if command_exists psql; then
        print_success "PostgreSQL client is installed"
    else
        print_warning "PostgreSQL client is not installed (optional)"
    fi
    
    # Check for missing required dependencies
    if [ ${#missing_deps[@]} -gt 0 ]; then
        print_error "Missing required dependencies: ${missing_deps[*]}"
        echo ""
        echo "Please install the missing dependencies:"
        echo "  - Go: https://golang.org/dl/"
        exit 1
    fi
}

# Setup environment file
setup_env() {
    print_header "Setting Up Environment Variables"
    
    if [ -f ".env" ]; then
        print_warning ".env file already exists"
        read -p "Do you want to overwrite it? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_info "Skipping .env setup"
            return
        fi
    fi
    
    if [ -f ".env.example" ]; then
        cp .env.example .env
        print_success "Created .env file from .env.example"
        
        # Prompt for configuration
        read -p "Do you want to customize database settings now? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            echo ""
            read -p "Database Host [localhost]: " DB_HOST
            DB_HOST=${DB_HOST:-localhost}
            
            read -p "Database Port [5432]: " DB_PORT
            DB_PORT=${DB_PORT:-5432}
            
            read -p "Database Name [gomodular]: " DB_NAME
            DB_NAME=${DB_NAME:-gomodular}
            
            read -p "Database User [postgres]: " DB_USER
            DB_USER=${DB_USER:-postgres}
            
            read -sp "Database Password [postgres]: " DB_PASSWORD
            DB_PASSWORD=${DB_PASSWORD:-postgres}
            echo ""
            
            read -p "Server Port [4040]: " SERVER_PORT
            SERVER_PORT=${SERVER_PORT:-4040}
            
            # Update .env file
            sed -i.bak "s/DB_HOST=.*/DB_HOST=$DB_HOST/" .env
            sed -i.bak "s/DB_PORT=.*/DB_PORT=$DB_PORT/" .env
            sed -i.bak "s/DB_NAME=.*/DB_NAME=$DB_NAME/" .env
            sed -i.bak "s/DB_USER=.*/DB_USER=$DB_USER/" .env
            sed -i.bak "s/DB_PASSWORD=.*/DB_PASSWORD=$DB_PASSWORD/" .env
            sed -i.bak "s/SERVER_PORT=.*/SERVER_PORT=$SERVER_PORT/" .env
            rm .env.bak
            
            print_success "Updated .env with custom settings"
        fi
    else
        print_error ".env.example file not found"
        exit 1
    fi
}

# Install Go dependencies
install_dependencies() {
    print_header "Installing Go Dependencies"
    
    if [ -f "go.mod" ]; then
        print_info "Downloading Go modules..."
        go mod download
        print_success "Go modules downloaded"
        
        print_info "Tidying Go modules..."
        go mod tidy
        print_success "Go modules tidied"
    else
        print_error "go.mod file not found"
        exit 1
    fi
}

# Setup PostgreSQL with Docker
setup_docker_postgres() {
    if [ "$DOCKER_COMPOSE_AVAILABLE" = true ]; then
        print_header "Setting Up PostgreSQL with Docker"
        
        read -p "Do you want to start PostgreSQL using Docker Compose? (Y/n): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Nn]$ ]]; then
            print_info "Starting PostgreSQL container..."
            docker-compose up -d postgres
            
            print_info "Waiting for PostgreSQL to be ready..."
            sleep 5
            
            # Check if container is running
            if docker-compose ps postgres | grep -q "Up"; then
                print_success "PostgreSQL is running"
                DB_READY=true
            else
                print_error "Failed to start PostgreSQL"
                DB_READY=false
            fi
        else
            print_info "Skipping Docker PostgreSQL setup"
            DB_READY=false
        fi
    else
        DB_READY=false
    fi
}

# Run database migrations
run_migrations() {
    print_header "Running Database Migrations"
    
    if [ "$DB_READY" = false ]; then
        read -p "Is your PostgreSQL database ready? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_warning "Skipping migrations. You can run them later with: make migration-up"
            return
        fi
    fi
    
    print_info "Building application..."
    if go build -o bin/gomodular main.go; then
        print_success "Application built successfully"
        
        print_info "Running migrations..."
        if ./bin/gomodular db migrate up; then
            print_success "Migrations completed successfully"
            
            # Ask about seeding
            read -p "Do you want to seed the database with sample data? (y/N): " -n 1 -r
            echo
            if [[ $REPLY =~ ^[Yy]$ ]]; then
                if ./bin/gomodular db seed; then
                    print_success "Database seeded successfully"
                    echo ""
                    print_info "Sample admin user created:"
                    echo "  Email: admin@example.com"
                    echo "  Password: admin123"
                else
                    print_error "Failed to seed database"
                fi
            fi
        else
            print_error "Migration failed"
            print_warning "You can try running migrations manually with: make migration-up"
        fi
    else
        print_error "Failed to build application"
        exit 1
    fi
}

# Install development tools
install_dev_tools() {
    print_header "Installing Development Tools (Optional)"
    
    read -p "Do you want to install Air for hot reload? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        if command_exists air; then
            print_success "Air is already installed"
        else
            print_info "Installing Air..."
            if go install github.com/cosmtrek/air@latest; then
                print_success "Air installed successfully"
                print_info "You can use 'make dev' or 'air' for hot reload"
            else
                print_error "Failed to install Air"
            fi
        fi
    fi
    
    read -p "Do you want to install golang-migrate CLI? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        if command_exists migrate; then
            print_success "golang-migrate is already installed"
        else
            print_info "Installing golang-migrate..."
            if go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest; then
                print_success "golang-migrate installed successfully"
            else
                print_error "Failed to install golang-migrate"
            fi
        fi
    fi
}

# Build the application
build_application() {
    print_header "Building Application"
    
    print_info "Building binary..."
    if go build -o bin/gomodular main.go; then
        print_success "Application built successfully"
        
        # Get binary size
        if [[ "$OSTYPE" == "darwin"* ]]; then
            SIZE=$(du -h bin/gomodular | awk '{print $1}')
        else
            SIZE=$(du -h bin/gomodular | awk '{print $1}')
        fi
        print_info "Binary size: $SIZE"
    else
        print_error "Build failed"
        exit 1
    fi
}

# Run tests
run_tests() {
    print_header "Running Tests (Optional)"
    
    read -p "Do you want to run tests? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        print_info "Running tests..."
        if go test ./... -v; then
            print_success "All tests passed"
        else
            print_warning "Some tests failed"
        fi
    fi
}

# Display final instructions
display_instructions() {
    print_header "Setup Complete! 🎉"
    
    echo -e "${GREEN}Your Go Modular Monolith is ready!${NC}\n"
    
    echo "📋 Next Steps:"
    echo ""
    echo "1. Start the application:"
    echo "   ${BLUE}make run${NC}      (or)    ${BLUE}./bin/gomodular api${NC}"
    echo ""
    echo "2. With hot reload (if Air is installed):"
    echo "   ${BLUE}make dev${NC}      (or)    ${BLUE}air${NC}"
    echo ""
    echo "3. Access the application:"
    echo "   ${BLUE}http://localhost:4040${NC}"
    echo ""
    echo "4. View API documentation:"
    echo "   ${BLUE}http://localhost:4040/docs${NC}"
    echo ""
    echo "5. Health check endpoints:"
    echo "   ${BLUE}http://localhost:4040/health${NC}"
    echo "   ${BLUE}http://localhost:4040/health/live${NC}"
    echo "   ${BLUE}http://localhost:4040/health/ready${NC}"
    echo ""
    echo "📚 Available Modules & Endpoints:"
    echo "   • Health Check  - 3 endpoints"
    echo "   • Users         - 6 endpoints (/api/v1/users)"
    echo "   • Categories    - 6 endpoints (/api/v1/categories)"
    echo "   • Products      - 6 endpoints (/api/v1/products)"
    echo ""
    echo "🛠️  Useful Commands:"
    echo "   ${BLUE}make help${NC}              - Show all available commands"
    echo "   ${BLUE}make migration-create${NC}  - Create new migration"
    echo "   ${BLUE}make test${NC}              - Run tests"
    echo "   ${BLUE}make docker-up${NC}         - Start all Docker services"
    echo ""
    echo "📖 Documentation:"
    echo "   • README.md       - Main documentation"
    echo "   • SETUP.md        - Detailed setup guide"
    echo "   • MODULES.md      - Module documentation"
    echo "   • IMPROVEMENTS.md - Features and improvements"
    echo "   • PRODUCTION.md   - Production deployment guide"
    echo ""
    
    if [ -f ".env" ]; then
        echo "⚙️  Configuration file: ${BLUE}.env${NC}"
    fi
    
    echo ""
    print_success "Happy coding! 🚀"
}

# Main setup flow
main() {
    clear
    echo -e "${GREEN}"
    echo "╔════════════════════════════════════════════════════════════╗"
    echo "║                                                            ║"
    echo "║            GoModular - Go Modular Monolith                 ║"
    echo "║                   Setup Script v1.0                        ║"
    echo "║                                                            ║"
    echo "╚════════════════════════════════════════════════════════════╝"
    echo -e "${NC}"
    echo ""
    
    # Run setup steps
    check_prerequisites
    setup_env
    install_dependencies
    
    # Optional: Setup Docker PostgreSQL
    if [ "$DOCKER_AVAILABLE" = true ] && [ "$DOCKER_COMPOSE_AVAILABLE" = true ]; then
        setup_docker_postgres
    else
        print_warning "Docker not available. Please ensure PostgreSQL is running manually."
        DB_READY=false
    fi
    
    # Build application
    build_application
    
    # Run migrations
    run_migrations
    
    # Optional: Install dev tools
    install_dev_tools
    
    # Optional: Run tests
    run_tests
    
    # Display final instructions
    display_instructions
}

# Run main function
main
