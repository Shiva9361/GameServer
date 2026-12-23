.PHONY: test race fuzz soak client e2e covers docker

test: client
	go vet ./...
	go test ./...

race:
	go test -race -count=3 ./gameserver .
	go test -race ./games/...

fuzz:
	go test ./games -run NONE -fuzz FuzzHandle -fuzztime 40s -parallel 4

soak:
	go test -race -run TestSoak -soak 45s -v .

client:
	node --test tools/

# once: cd e2e && npm ci && npx playwright install chromium
e2e:
	cd e2e && npx playwright test

covers:
	node tools/covers.mjs
	node tools/ludo.mjs

docker:
	docker build -t playloop .
