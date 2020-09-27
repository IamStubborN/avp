run-project:
	./build/avp

build-project:
	wails build -d -p

build-windows:
	wails build -d -p -x windows/amd64

w-serve:
	wails serve

f-serve:
	cd frontend && yarn serve

all: build-project run-project
