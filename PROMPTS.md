# AI Prompts Used During Development

This document contains the prompts used to assist in the development of this technical assessment using Claude AI.

---

# Prompt 1 – Initial Project Generation

```
You are a Senior Full Stack Software Engineer with over 15 years of experience building production-ready applications.

Your task is to build an entire technical assessment from scratch.

The goal is NOT simply to make it work.
The goal is to produce code that a senior engineer would be proud to submit during a software engineering interview.

Think carefully before writing any code.

PROJECT

Build a Full Stack Calculator Application.

The project must contain:

• React frontend (TypeScript)
• Go backend
• REST API
• Unit tests
• Documentation
• Docker support
• Clean architecture
• Production-quality code

Assume this project will be reviewed by senior software engineers.

Every design decision should prioritize:

- Maintainability
- Readability
- Scalability
- Testability
- Simplicity

Do not overengineer, but do not produce beginner-level code.

Frontend

Technology:

- React
- TypeScript
- Vite
- Functional Components
- React Hooks

Backend

Technology:

- Go (latest stable version)
- Standard Library whenever possible
- Chi router
- REST API

Testing

Frontend

- Vitest
- React Testing Library

Backend

- Go testing package
- Table-driven tests

Required operations:

- Addition
- Subtraction
- Multiplication
- Division

Optional operations:

- Exponentiation
- Square Root
- Percentage

The backend should expose a REST API with proper validation, structured JSON responses, comprehensive error handling, and a layered architecture separating handlers, services, business logic, and models.

The frontend should consume the backend API, include input validation, responsive design, loading states, and user-friendly error handling.

Generate a professional README with setup instructions, architecture explanation, API documentation, Docker usage, testing instructions, and design decisions.

Create Dockerfiles for both frontend and backend together with a docker-compose.yml.

Generate the entire project file by file. If the response exceeds the context window, stop naturally and wait for the instruction "continue".
```

---

# Prompt 2 – User Interface Improvement

```
Can you redesign the calculator so it doesn't ask for "First Number" and "Second Number"?

Instead, make it behave like a real calculator.

Requirements:

- Numeric keypad (0–9)
- Decimal button
- Clear (C)
- Backspace
- Equals (=)
- Buttons for +, -, ×, ÷
- Buttons for exponentiation (^), square root (√), and percentage (%)

The frontend should continue consuming the backend REST API for calculations.

The design should be clean, modern, and minimalistic.

Preferred colors:

- Light pink
- Soft pastel yellow

Use rounded buttons, subtle shadows, and a pleasant modern appearance while keeping the interface responsive and easy to use.
```

---

# Prompt 3 – Code Refinement

```
Review the entire project as if you were a senior software engineer performing a pull request review.

Improve code readability, remove duplicated code, simplify components where possible, and ensure idiomatic Go and modern React best practices.

Do not change the external behavior of the application.

Focus on maintainability, testability, clean architecture, and production-quality code.

Also verify that the README, Docker configuration, and unit tests are complete and consistent.
```

---

# Notes

AI was used as an engineering assistant to accelerate implementation, while the generated code was reviewed, executed locally, tested, and adjusted before submission.
