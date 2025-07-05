package seeds

import (
	"context"
	"database/sql"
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

func CreateUser(db *pgxpool.Pool, user User) error {
	_, err := db.Exec(context.Background(), `INSERT INTO authz.users (
user_id,
service_id
) VALUES (
 $1,$2
)`,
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

func CreateService(ctx context.Context, db *pgxpool.Pool, service Service) (uuid.UUID, error) {
	row := db.QueryRow(ctx, `INSERT INTO authz.services (
name
) VALUES (
 $1
) returning id`,
		service.Name,
	)

	var id uuid.UUID

	err := row.Scan(&id)

	return id, err
}

const createPermission = `-- name: CreatePermission :one
    INSERT INTO authz.permissions (name,description,statement,service_id,tenant_id)
        values($1,$2,$3,$4,$5) returning id
`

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
) (uuid.UUID, error) {
	row := db.QueryRow(ctx, createPermission,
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

const createTenent = `-- name: CreateTenant :exec
    insert into authz.tenants (
                         tenant_name,
                         service_id
        ) values ($1, $2) returning id 
`

type CreateTenentParams struct {
	TenantName string    `json:"tenant_name"`
	ServiceID  uuid.UUID `json:"service_id"`
}

func CreateTenent(ctx context.Context, db *pgxpool.Pool,
	arg CreateTenentParams) (uuid.UUID, error) {
	row := db.QueryRow(ctx, createTenent, arg.TenantName, arg.ServiceID)

	var id uuid.UUID

	err := row.Scan(&id)

	return id, err
}

const createRole = `-- name: CreateRole :one
with _tenant as(
    select t.id as tenant_id from authz.tenants t where t.tenant_name=$1 AND t.service_id=$2 AND t.deleted_at IS NULL
), _role as(
    insert into authz.roles(name, tenant_id) select $3,tenant_id from _tenant
        returning  id as role_id,name,created_at,status
),_rp as(
    insert into authz.role_permissions (role_id,permission_id)
        select role_id,
		authz.permissions.id 
		from _role, authz.permissions 
		where authz.permissions.id =ANY($4::uuid[]) and
		 authz.permissions.deleted_at IS NULL ON CONFLICT DO NOTHING returning id
)select _role.role_id from _role;
`

type CreateRoleParams struct {
	TenantName string      `json:"tenant_name"`
	ServiceID  uuid.UUID   `json:"service_id"`
	Name       string      `json:"name"`
	Column4    []uuid.UUID `json:"column4"`
}

func CreateRole(ctx context.Context, db *pgxpool.Pool, arg CreateRoleParams) (uuid.UUID, error) {
	row := db.QueryRow(ctx, createRole,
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

const assignRole = `-- name: AssignRole :exec
WITH new_row AS (
    INSERT INTO authz.users (user_id,  service_id) 
	select $1,$2 where not exists(select id from authz.users
		 where user_id=$1 and service_id=$2 and deleted_at is null)returning id
),_user as(
    SELECT id FROM new_row
    UNION
    SELECT id FROM authz.users WHERE user_id=$1 and service_id=$2 and deleted_at is null
)
insert into authz.tenant_users_roles(tenant_id, user_id, role_id)
select authz.tenants.id,_user.id,authz.roles.id
from authz.roles,authz.tenants,_user  where authz.tenants.tenant_name=$4 
and authz.tenants.deleted_at IS NULL and authz.roles.id=$3  
and authz.roles.tenant_id=tenants.id and authz.roles.deleted_at is null
`

type AssignRoleParams struct {
	UserID     uuid.UUID `json:"user_id"`
	ServiceID  uuid.UUID `json:"service_id"`
	ID         uuid.UUID `json:"id"`
	TenantName string    `json:"tenant_name"`
}

func AssignRole(ctx context.Context, db *pgxpool.Pool, arg AssignRoleParams) error {
	_, err := db.Exec(ctx, assignRole,
		arg.UserID,
		arg.ServiceID,
		arg.ID,
		arg.TenantName,
	)

	return err
}
