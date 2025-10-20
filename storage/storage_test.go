package storage

import "testing"

func TestUserLifecycle(t *testing.T) {
	store := NewStore()

	user := store.CreateUser("Alice")
	if user.ID != 1 {
		t.Fatalf("expected user ID 1, got %d", user.ID)
	}
	if user.Name != "Alice" {
		t.Fatalf("expected name Alice, got %s", user.Name)
	}

	fetched, err := store.GetUser(user.ID)
	if err != nil {
		t.Fatalf("GetUser returned error: %v", err)
	}
	if fetched != user {
		t.Fatalf("fetched user mismatch: %+v != %+v", fetched, user)
	}

	users := store.ListUsers()
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0] != user {
		t.Fatalf("expected users[0] to equal created user")
	}

	if err := store.DeleteUser(user.ID); err != nil {
		t.Fatalf("DeleteUser returned error: %v", err)
	}

	if _, err := store.GetUser(user.ID); err != ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound after delete, got %v", err)
	}
}

func TestCategoryLifecycle(t *testing.T) {
	store := NewStore()

	category := store.CreateCategory("Food")
	if category.ID != 1 {
		t.Fatalf("expected category ID 1, got %d", category.ID)
	}

	categories := store.ListCategories()
	if len(categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(categories))
	}
	if categories[0] != category {
		t.Fatalf("expected categories[0] to equal created category")
	}

	if err := store.DeleteCategory(category.ID); err != nil {
		t.Fatalf("DeleteCategory returned error: %v", err)
	}

	if err := store.DeleteCategory(category.ID); err != ErrCategoryNotFound {
		t.Fatalf("expected ErrCategoryNotFound, got %v", err)
	}
}

func TestRecordLifecycleAndFiltering(t *testing.T) {
	store := NewStore()

	user1 := store.CreateUser("Alice")
	user2 := store.CreateUser("Bob")
	category1 := store.CreateCategory("Food")
	category2 := store.CreateCategory("Transport")

	record1, err := store.CreateRecord(user1.ID, category1.ID, 10.5)
	if err != nil {
		t.Fatalf("CreateRecord returned error: %v", err)
	}
	if record1.ID != 1 {
		t.Fatalf("expected record ID 1, got %d", record1.ID)
	}
	if record1.CreatedAt.IsZero() {
		t.Fatalf("expected CreatedAt to be set")
	}

	record2, err := store.CreateRecord(user1.ID, category2.ID, 5)
	if err != nil {
		t.Fatalf("CreateRecord returned error: %v", err)
	}

	_, err = store.CreateRecord(user2.ID, 999, 1)
	if err != ErrCategoryNotFound {
		t.Fatalf("expected ErrCategoryNotFound, got %v", err)
	}

	records, err := store.FilterRecords(nil, nil)
	if err != ErrRecordFilterInvalid {
		t.Fatalf("expected ErrRecordFilterInvalid, got %v", err)
	}

	userID := user1.ID
	records, err = store.FilterRecords(&userID, nil)
	if err != nil {
		t.Fatalf("FilterRecords by user returned error: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records for user1, got %d", len(records))
	}

	categoryID := category1.ID
	records, err = store.FilterRecords(&userID, &categoryID)
	if err != nil {
		t.Fatalf("FilterRecords by user and category returned error: %v", err)
	}
	if len(records) != 1 || records[0].ID != record1.ID {
		t.Fatalf("expected only record1, got %+v", records)
	}

	if err := store.DeleteRecord(record2.ID); err != nil {
		t.Fatalf("DeleteRecord returned error: %v", err)
	}

	if err := store.DeleteRecord(record2.ID); err != ErrRecordNotFound {
		t.Fatalf("expected ErrRecordNotFound, got %v", err)
	}
}
