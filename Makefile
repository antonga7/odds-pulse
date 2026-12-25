.PHONY: review

review:
	repomix --ignore "go.sum,.env" --output project_review.txt

dokps:
	docker compose ps