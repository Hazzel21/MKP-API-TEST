📌 MKP API Skill Test
🚀 Tech Stack
- Language: Go (Golang)
- Database: PostgreSQL (raw query, no ORM) & MongoDB
- API Style: RESTful API
- Documentation: Postman Collection

⚙️ Setup Environment
1. Clone Repository
git clone https://github.com/<username>/<repo-name>.git
cd <repo-name>


2. Configure Environment Variables
Buat file .env atau gunakan environment sesuai kebutuhan:
POSTGRES_URI=postgres://<user>:<password>@localhost:5432/mkp
MONGO_URI=mongodb://localhost:27017
MONGO_DB=mkp

3. Run Server
go run main.go

Server akan berjalan di:
http://localhost:8080

📂 API Endpoints
👤 Users (PostgreSQL, raw query)
- POST /users/create → Create user
- POST /users/list → List all users
- POST /users/detail → Get user by ID
- POST /users/update → Update user
- POST /users/delete → Delete user
📦 Products (MongoDB)
- POST /product/create → Create product
- POST /product/list → List all products
- POST /product/detail → Get product by ID
- POST /product/update → Update product
- POST /product/delete → Delete product

✅ Validation Rules
- Email format must be valid (example@domain.com)
- Name length: min 3 chars, max 50 chars
- Body: cannot be empty for all endpoints

📖 Documentation
- Postman Collection tersedia di folder:
docs/MKP-API.postman_collection.json
- Import ke Postman → langsung bisa test semua endpoint.

