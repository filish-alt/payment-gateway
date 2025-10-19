package seeds

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4/pgxpool"
)

type User struct {
	ID        uuid.UUID    `json:"id"`
	UserID    uuid.UUID    `json:"user_id"`
	Status    string       `json:"status"`
	DeletedAt sql.NullTime `json:"deleted_at"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	ServiceID uuid.UUID    `json:"service_id"`
}

func CreateUser(db *pgxpool.Pool, user User, authzSchema string) error {
	_, err := db.Exec(context.Background(), fmt.Sprintf(`INSERT INTO %s.users (
user_id,
service_id
) VALUES (
 $1,$2
)`, authzSchema),
		user.UserID,
		user.ServiceID,
	)
	if err != nil {
		return err
	}

	return nil
}

type Service struct {
	ID        uuid.UUID    `json:"id"`
	Status    string       `json:"status"`
	Name      string       `json:"name"`
	Password  string       `json:"password"`
	DeletedAt sql.NullTime `json:"deleted_at"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

func CreateService(ctx context.Context, db *pgxpool.Pool, service Service, authzSchema string) (uuid.UUID, error) {
	row := db.QueryRow(ctx, fmt.Sprintf(`INSERT INTO %s.services (
name
) VALUES (
 $1
) returning id`, authzSchema),
		service.Name,
	)

	var id uuid.UUID

	err := row.Scan(&id)

	return id, err
}

type CreatePermissionParams struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Statement   pgtype.JSON `json:"statement"`
	ServiceID   uuid.UUID   `json:"service_id"`
	Tenant      uuid.UUID   `json:"tenant"`
}

func CreatePermission(
	ctx context.Context,
	db *pgxpool.Pool,
	arg CreatePermissionParams,
	authzSchema string,
) (uuid.UUID, error) {
	createPermissionQuery := fmt.Sprintf(`-- name: CreatePermission :one
    INSERT INTO %s.permissions (name,description,statement,service_id,tenant_id)
        values($1,$2,$3,$4,$5) returning id
`, authzSchema)

	row := db.QueryRow(ctx, createPermissionQuery,
		arg.Name,
		arg.Description,
		arg.Statement,
		arg.ServiceID,
		arg.Tenant,
	)

	var id uuid.UUID

	err := row.Scan(&id)

	return id, err
}

type CreateTenentParams struct {
	TenantName string    `json:"tenant_name"`
	ServiceID  uuid.UUID `json:"service_id"`
}

func CreateTenent(ctx context.Context, db *pgxpool.Pool,
	arg CreateTenentParams, authzSchema string) (uuid.UUID, error) {
	createTenentQuery := fmt.Sprintf(`-- name: CreateTenant :exec
    insert into %s.tenants (
                         tenant_name,
                         service_id
        ) values ($1, $2) returning id 
`, authzSchema)

	row := db.QueryRow(ctx, createTenentQuery, arg.TenantName, arg.ServiceID)

	var id uuid.UUID

	err := row.Scan(&id)

	return id, err
}

type CreateRoleParams struct {
	TenantName string      `json:"tenant_name"`
	ServiceID  uuid.UUID   `json:"service_id"`
	Name       string      `json:"name"`
	Column4    []uuid.UUID `json:"column4"`
}

func CreateRole(ctx context.Context, db *pgxpool.Pool, arg CreateRoleParams, authzSchema string) (uuid.UUID, error) {
	createRoleQuery := fmt.Sprintf(`-- name: CreateRole :one
with _tenant as(
    select t.id as tenant_id from %s.tenants t where t.tenant_name=$1 AND t.service_id=$2 AND t.deleted_at IS NULL
), _role as(
    insert into %[1]s.roles(name, tenant_id) select $3,tenant_id from _tenant
        returning  id as role_id,name,created_at,status
),_rp as(
    insert into %[1]s.role_permissions (role_id,permission_id)
        select role_id,
		%[1]s.permissions.id 
		from _role, %[1]s.permissions 
		where %[1]s.permissions.id =ANY($4::uuid[]) and
		 %[1]s.permissions.deleted_at IS NULL ON CONFLICT DO NOTHING returning id
)select _role.role_id from _role;
`, authzSchema)

	row := db.QueryRow(ctx, createRoleQuery,
		arg.TenantName,
		arg.ServiceID,
		arg.Name,
		arg.Column4,
	)

	var i uuid.UUID

	err := row.Scan(
		&i,
	)

	return i, err
}

type AssignRoleParams struct {
	UserID     uuid.UUID `json:"user_id"`
	ServiceID  uuid.UUID `json:"service_id"`
	ID         uuid.UUID `json:"id"`
	TenantName string    `json:"tenant_name"`
}

func AssignRole(ctx context.Context, db *pgxpool.Pool, arg AssignRoleParams, authzSchema string) error {
	assignRoleQuery := fmt.Sprintf(`-- name: AssignRole :exec
WITH new_row AS (
    INSERT INTO %s.users (user_id,  service_id) 
	select $1,$2 where not exists(select id from %[1]s.users
		 where user_id=$1 and service_id=$2 and deleted_at is null)returning id
),_user as(
    SELECT id FROM new_row
    UNION
    SELECT id FROM %[1]s.users WHERE user_id=$1 and service_id=$2 and deleted_at is null
)
insert into %[1]s.tenant_users_roles(tenant_id, user_id, role_id)
select %[1]s.tenants.id,_user.id,%[1]s.roles.id
from %[1]s.roles,%[1]s.tenants,_user  where %[1]s.tenants.tenant_name=$4 
and %[1]s.tenants.deleted_at IS NULL and %[1]s.roles.id=$3  
and %[1]s.roles.tenant_id=tenants.id and %[1]s.roles.deleted_at is null
`, authzSchema)

	_, err := db.Exec(ctx, assignRoleQuery,
		arg.UserID,
		arg.ServiceID,
		arg.ID,
		arg.TenantName,
	)

	return err
}
