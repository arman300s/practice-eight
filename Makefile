.PHONY: task1 task2 task3 all

task1:
	go test -v . -run '^(TestAdd|TestDivide|TestSubtractTableDriven)$$'

task2:
	go test -v ./service -run '^(TestGetUserByID|TestCreateUser|TestRegisterUser|TestUpdateUserName|TestDeleteUser)$$'

task3:
	go test -v ./service -run '^TestGetRate'

all: task1 task2 task3

