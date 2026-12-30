package farms

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestCreateFarm_Success(t *testing.T) {
	repo := newMemFarmRepo()
	service := newFarmService(repo)
	actor := uuid.New()
	farm, err := service.Create(context.Background(), actor, CreateFarmRequest{Name: "North Farm", Code: "north"}, "req-1")
	if err != nil {
		t.Fatal(err)
	}
	if farm.Code != "NORTH" {
		t.Fatalf("code = %s", farm.Code)
	}
	member, err := repo.IsMember(context.Background(), actor, farm.ID)
	if err != nil || !member {
		t.Fatal("expected actor membership")
	}
}

func TestCreateFarm_DuplicateCode(t *testing.T) {
	repo := newMemFarmRepo()
	service := newFarmService(repo)
	actor := uuid.New()
	if _, err := service.Create(context.Background(), actor, CreateFarmRequest{Name: "North Farm", Code: "NORTH"}, "req-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(context.Background(), actor, CreateFarmRequest{Name: "Other Farm", Code: "NORTH"}, "req-2"); err != ErrFarmAlreadyExists {
		t.Fatalf("err = %v", err)
	}
}

func TestGetFarm_AccessDenied(t *testing.T) {
	repo := newMemFarmRepo()
	service := newFarmService(repo)
	farmID := uuid.New()
	repo.farms[farmID] = Farm{ID: farmID, Name: "Hidden", Code: "HID", Status: "ACTIVE", Version: 1}
	if _, err := service.Get(context.Background(), uuid.New(), farmID); err != ErrFarmAccessDenied {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateFarm_StaleVersion(t *testing.T) {
	repo := newMemFarmRepo()
	service := newFarmService(repo)
	actor := uuid.New()
	farm, err := service.Create(context.Background(), actor, CreateFarmRequest{Name: "North Farm", Code: "NORTH"}, "req-1")
	if err != nil {
		t.Fatal(err)
	}
	name := "Updated Farm"
	if _, err := service.Update(context.Background(), actor, farm.ID, UpdateFarmRequest{Name: &name, Version: 99}, "req-2"); err != ErrStaleFarmVersion {
		t.Fatalf("err = %v", err)
	}
}
