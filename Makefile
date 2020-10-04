run-project:
	./avp

embed:
	cd ./backend && rice embed-go

f-build:
	cd ./frontend && yarn build

build-project: f-build embed
	go build -o avp ./backend

build-windows: f-build embed
	GOOS=windows GOARCH=amd64 go build -o avp.exe -ldflags -H=windowsgui ./backend

serve: f-build embed
	go run ./backend

b-serve:
	go run ./backend

f-serve:
	cd ./frontend && yarn serve

all: build-project run-project
