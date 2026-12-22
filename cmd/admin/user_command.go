package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/KhaledMo94/go-chat/internal/config/load"
	"github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/model"
	repo "github.com/KhaledMo94/go-chat/internal/repository/postgres"
	"github.com/KhaledMo94/go-chat/internal/service"
	"github.com/KhaledMo94/go-chat/internal/user"
)

func userCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: admin user <create|get|list|update|delete>")
	}
	switch args[0] {
	case "create":
		return createUser(args[1:])
	case "get":
		return getUser(args[1:])
	case "list":
		return listUsers(args[1:])
	case "update":
		return updateUser(args[1:])
	case "delete":
		return deleteUser(args[1:])
	default:
		return fmt.Errorf("usage: admin user <create|get|list|update|delete>")
	}
}

func createUser(args []string) error {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	name := fs.String("name", "", "user name")
	email := fs.String("email", "", "user email")
	password := fs.String("password", "", "user password")
	image := fs.String("image", "", "image URL or path")
	fcm := fs.String("fcm", "", "FCM token")
	if err := fs.Parse(args); err != nil {
		return err
	}

	record := &model.User{
		Name:     *name,
		Email:    *email,
		Password: *password,
		Image:    user.StringPtr(*image),
		FCMToken: user.StringPtr(*fcm),
	}
	if err := user.SetBearerToken(record); err != nil {
		return err
	}

	svc, closeDB, err := openUserService()
	if err != nil {
		return err
	}
	defer closeDB()

	if err := svc.Create(context.Background(), record); err != nil {
		return err
	}
	printUser(record)
	return nil
}

func getUser(args []string) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	id := fs.Int64("id", 0, "user id")
	email := fs.String("email", "", "user email")
	if err := fs.Parse(args); err != nil {
		return err
	}

	svc, closeDB, err := openUserService()
	if err != nil {
		return err
	}
	defer closeDB()

	ctx := context.Background()
	var record model.User
	switch {
	case *id > 0:
		record, err = svc.GetByID(ctx, *id)
	case strings.TrimSpace(*email) != "":
		record, err = svc.GetByEmail(ctx, *email)
	default:
		return fmt.Errorf("get user: --id or --email is required")
	}
	if err != nil {
		return err
	}
	printUser(&record)
	return nil
}

func listUsers(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("list users: this command does not accept arguments")
	}

	svc, closeDB, err := openUserService()
	if err != nil {
		return err
	}
	defer closeDB()

	records, err := svc.GetAll(context.Background())
	if err != nil {
		return err
	}
	printUsers(records)
	return nil
}

func updateUser(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	id := fs.Int64("id", 0, "user id")
	name := fs.String("name", "", "user name")
	email := fs.String("email", "", "user email")
	password := fs.String("password", "", "user password")
	image := fs.String("image", "", "image URL or path")
	fcm := fs.String("fcm", "", "FCM token")
	rotateToken := fs.Bool("rotate-token", false, "generate a new bearer token")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id < 1 {
		return fmt.Errorf("update user: --id is required")
	}

	svc, closeDB, err := openUserService()
	if err != nil {
		return err
	}
	defer closeDB()

	ctx := context.Background()
	record, err := svc.GetByID(ctx, *id)
	if err != nil {
		return err
	}

	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["name"] {
		record.Name = *name
	}
	if set["email"] {
		record.Email = *email
	}
	if set["password"] {
		record.Password = *password
	}
	if set["image"] {
		record.Image = user.StringPtr(*image)
	}
	if set["fcm"] {
		record.FCMToken = user.StringPtr(*fcm)
	}
	if *rotateToken {
		if err := user.SetBearerToken(&record); err != nil {
			return err
		}
	}

	if err := svc.Update(ctx, &record); err != nil {
		return err
	}
	printUser(&record)
	return nil
}

func deleteUser(args []string) error {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	id := fs.Int64("id", 0, "user id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id < 1 {
		return fmt.Errorf("delete user: --id is required")
	}

	svc, closeDB, err := openUserService()
	if err != nil {
		return err
	}
	defer closeDB()

	if err := svc.Delete(context.Background(), *id); err != nil {
		return err
	}
	fmt.Printf("deleted user %d\n", *id)
	return nil
}

func openUserService() (*service.UserService, func(), error) {
	cfg, err := load.Load()
	if err != nil {
		return nil, nil, err
	}
	db, err := postgres.New(context.Background(), cfg.Postgres)
	if err != nil {
		return nil, nil, err
	}
	users := repo.NewUserRepository(db)
	svc := service.NewUserService(users, users, users, users)
	return svc, db.Close, nil
}

func printUser(record *model.User) {
	fmt.Printf("id: %d\n", record.ID)
	fmt.Printf("name: %s\n", record.Name)
	fmt.Printf("email: %s\n", record.Email)
	fmt.Printf("image: %s\n", deref(record.Image))
	fmt.Printf("fcm_token: %s\n", deref(record.FCMToken))
	fmt.Printf("bearer_token: %s\n", deref(record.BearerToken))
}

func printUsers(records []model.User) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tEMAIL")
	for _, record := range records {
		fmt.Fprintf(writer, "%d\t%s\t%s\n", record.ID, record.Name, record.Email)
	}
	_ = writer.Flush()
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
