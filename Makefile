IMAGE     := poc-k8s-jobs
TAG       := latest
NAMESPACE := poc-k8s-jobs

.PHONY: deps build apply deploy logs worker-logs clean test-ingest test-report

## deps: Download Go dependencies and generate go.sum
deps:
	go mod tidy

## build: Build the Docker image (contains both api and worker binaries)
build:
	docker build -t $(IMAGE):$(TAG) .

## apply: Apply all Kubernetes manifests
apply:
	kubectl apply -f k8s/namespace.yaml
	kubectl apply -f k8s/secret.yaml
	kubectl apply -f k8s/postgres.yaml
	kubectl apply -f k8s/rbac.yaml
	kubectl apply -f k8s/deployment.yaml
	kubectl apply -f k8s/service.yaml

## deploy: Build image and roll out to the local Docker Desktop cluster
deploy: build apply
	kubectl rollout restart deployment/poc-k8s-jobs-api -n $(NAMESPACE)
	kubectl rollout status  deployment/poc-k8s-jobs-api -n $(NAMESPACE)

## logs: Tail API logs
logs:
	kubectl logs -f deployment/poc-k8s-jobs-api -n $(NAMESPACE)

## worker-logs: Show logs of the most recent worker Job pod
worker-logs:
	@POD=$$(kubectl get pods -n $(NAMESPACE) -l component=worker \
	  --sort-by=.metadata.creationTimestamp -o name | tail -1); \
	if [ -z "$$POD" ]; then echo "no worker pods found"; exit 1; fi; \
	kubectl logs -n $(NAMESPACE) $$POD

## clean: Delete the entire namespace and all resources within it
clean:
	kubectl delete namespace $(NAMESPACE) --ignore-not-found

## test-ingest: Send a sample ingest payload to the local API
test-ingest:
	curl -s -X POST http://localhost:30080/ingest \
	  -H 'Content-Type: application/json' \
	  -d '{ \
	    "works": [{ \
	      "title": "Bohemian Rhapsody", \
	      "duration_seconds": 354, \
	      "ice_work_key": "ICE-QUE-001", \
	      "ips": [ \
	        {"name": "Freddie Mercury", "role": "composer"}, \
	        {"name": "Queen",           "role": "artist"}, \
	        {"name": "EMI Music",       "role": "publisher"} \
	      ], \
	      "usages": [ \
	        {"source_name": "BBC Radio 1", "started_at": "2025-01-01T10:00:00Z", "ended_at": "2025-01-01T10:05:54Z"}, \
	        {"source_name": "Spotify",     "started_at": "2025-01-02T14:00:00Z", "ended_at": "2025-01-02T14:05:54Z"} \
	      ] \
	    }] \
	  }' | jq .

## test-report: Trigger a report generation Kubernetes Job
test-report:
	curl -s -X POST http://localhost:30080/reports/generate | jq .

## gen-testdata: Regenerate testdata/ingest_1000.json
gen-testdata:
	go run ./scripts/gen-testdata > testdata/ingest_1000.json

## ingest-testdata: Send testdata/ingest_1000.json to the API
ingest-testdata:
	curl -s -X POST http://localhost:30080/ingest \
	  -H 'Content-Type: application/json' \
	  -d @testdata/ingest_1000.json | jq .
