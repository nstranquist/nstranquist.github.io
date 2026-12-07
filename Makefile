.PHONY: render check typecheck test verify hygiene serve

render:
	go run ./tools/render --root .

check:
	go run ./tools/render --root . --check

typecheck:
	go vet ./tools/render

test:
	go test ./tools/render

hygiene:
	perl scripts/public-hygiene-scan release HEAD

verify: typecheck test render check

serve: render
	python3 -m http.server 8766 --bind 127.0.0.1
