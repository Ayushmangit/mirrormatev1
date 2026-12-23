.PHONY: up down run test seed load explain redis worker jobs claim

up:
	docker compose up -d --wait

down:
	docker compose down

run:
	go build -o bin/api ./cmd/api
	./bin/api

#one package at a time: the tests share one database
test:
	go test -race -p 1 ./...

#fill the database with a graph of 100,000 users (it empties it first)
seed:
	go run ./cmd/seed --users 100000 --seed 1

#run a k6 script from load/ , in Docker: make load S=feed
load:
	docker compose run --rm -e VUS -e READERS -e AUTHORS -e FIRST k6 run /load/$(S).js

#what postgres does to build one user's feed : make explain U=42
Q ?= feed
explain:
	@docker compose exec -T postgres psql -U admin -d mirrormate -v user=$(U) < cmd/db/explain/${Q}.sql \
		| grep -E "Scan|Execution"

# one Redis command, run in the container: make redis C="dbsize"
redis:
	redis-cli -u "$${REDIS_ADDR}" $(C)

# the queue: how many jobs are waiting, running and dead , and two of them: running ones first
jobs:
	@docker compose exec postgres psql -U admin -d mirrormate \
		-c "select count(*) filter (where status = 'waiting') as waiting, \
		count(*) filter (where status = 'running') as running, \
		count(*) filter (where status = 'dead') as dead, \
		max(now() - created_at) filter (where status <> 'dead')::interval(0) as oldest from jobs" \
		-c "select id,kind,status,payload from jobs where status <> 'dead' order by status, id limit 2"

# the dead list: jobs that used up their attempts, and the last thing that went wrong
dead:
	@docker compose exec postgres psql -U admin -d mirrormate \
		-c "select id,kind,attempts,left(last_error,84) as last_error \
		from jobs where status = 'dead' order by id"

#send dead jobs back to the queue with a fresh count: all of them, or make retry ID=7
retry:
	@docker compose exec postgres psql -U admin -d mirrormate \
		-c "update jobs set status = 'waiting',attempts = 0,run_at = now() \
		where status = 'dead' $(if $(ID),and id = $(ID))"

#a job that can never work: its author is a name , and the handler wants a number
poison:
	@docker compose exec postgres psql -U admin -d mirrormate \
		-c "insert into jobs (kind,payload) \
		values('fanout',jsonb_build_object('author','alice','post',1))"

# a worker, played by hand: begin, pick a job with db/claim.sql, hold it for 8 seconds , roll back
claim:
	@docker compose exec -T postgres psql -U admin -d mirrormate -q \
		-c 'begin' -c '\timing on' -f - -c '\timing off' -c '\! sleep 8' -c 'rollback' <cmd/db/claim.sql

#build the worker into bin/ and run it
worker:
	go build -o bin/worker ./cmd/worker
	./bin/worker

