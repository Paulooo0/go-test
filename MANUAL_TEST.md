Open 3 terminals
### Terminal 1
```
cd backend && npm start
```

### Terminal 2
```
cd Go-service && make run
```

### Terminal 3
Use the following cURL commands:

1. Test Backend Authentication
```
curl -s http://localhost:5007/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin@school-admin.com","password":"3OU4zn3q6Zh9"}'
```

2. Test Go Service
```
curl -i http://localhost:8080/api/v1/students/2/report
```

3. Save PDF to file
```
curl -s http://localhost:8080/api/v1/students/2/report -o report.pdf && file report.pdf
```

Test Error Cases
```
# Invalid ID (should be 400)
curl -i http://localhost:8080/api/v1/students/invalid/report

# Non-existent student (should be 404)
curl -i http://localhost:8080/api/v1/students/99999/report
```