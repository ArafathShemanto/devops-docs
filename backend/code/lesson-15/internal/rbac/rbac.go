// Package rbac says what each role may do (role-based access control).
// Code asks "may this role do this?", never "is this the owner?": the
// answer for each role lives in one place, Matrix, instead of in every
// handler.
package rbac

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"gorm.io/gorm"
)

// Every permission in the shop, as "thing:action".
const (
	ProductWrite  = "product:write"  // add and edit products
	ProductDelete = "product:delete" // remove a product
	CategoryWrite = "category:write" // add, edit and remove categories
	CouponWrite   = "coupon:write"   // make discount coupons
	StockWrite    = "stock:write"    // change how many are in stock
	OrderReadAll  = "order:read_all" // see every customer's orders
	OrderStatus   = "order:status"   // move an order on: processing, shipped, ...
	OrderRefund   = "order:refund"   // give a customer's money back
	OrderOwn      = "order:own"      // place and see your own orders
	CartUse       = "cart:use"       // have a cart
	UserRead      = "user:read"      // see the list of users
	UserRole      = "user:role"      // change someone's role
	AuditRead     = "audit:read"     // read the audit log
	ReportRead    = "report:read"    // see sales reports
)

// Matrix is role -> what it may do. It is the one place that decides: a
// change here goes through git and code review like any other change.
// The owner has no "can do everything" switch; it gets a list like the rest.
var Matrix = map[string][]string{
	"owner": {ProductWrite, ProductDelete, CategoryWrite, CouponWrite, StockWrite,
		OrderReadAll, OrderStatus, OrderRefund, UserRead, UserRole, AuditRead, ReportRead},
	"manager": {ProductWrite, CategoryWrite, CouponWrite, StockWrite,
		OrderReadAll, OrderStatus, OrderRefund, UserRead, ReportRead},
	"staff":    {StockWrite, OrderReadAll, OrderStatus},
	"customer": {CartUse, OrderOwn},
}

// grant is one row of role_permissions, with names instead of ids.
type grant struct {
	Role string
	Perm string
}

const grantsSQL = `SELECT r.name AS role, p.name AS perm
FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id`

// Seeder makes the permissions and role_permissions tables match Matrix:
// it adds what is missing and takes away what Matrix doesn't have. A grant
// added by hand in psql is gone at the next start.
func Seeder(tx *gorm.DB) error {
	var have []grant
	if err := tx.Raw(grantsSQL).Scan(&have).Error; err != nil {
		return err
	}
	had := make(map[grant]bool, len(have))
	for _, g := range have {
		had[g] = true
	}

	added := 0
	for role, perms := range Matrix {
		for _, perm := range perms {
			if had[grant{role, perm}] {
				delete(had, grant{role, perm})
				continue
			}
			if err := tx.Exec("INSERT INTO permissions (name) VALUES (?) ON CONFLICT (name) DO NOTHING", perm).Error; err != nil {
				return err
			}
			res := tx.Exec(`INSERT INTO role_permissions (role_id, permission_id)
				SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = ? AND p.name = ?`, role, perm)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return fmt.Errorf("rbac: role %q is not in the roles table", role)
			}
			added++
		}
	}

	// What is left in had is in the database but not in Matrix.
	for g := range had {
		err := tx.Exec(`DELETE FROM role_permissions rp USING roles r, permissions p
			WHERE rp.role_id = r.id AND rp.permission_id = p.id AND r.name = ? AND p.name = ?`, g.Role, g.Perm).Error
		if err != nil {
			return err
		}
		slog.Warn("permission revoked: not in rbac.Matrix", "role", g.Role, "perm", g.Perm)
	}
	if added > 0 {
		slog.Info("permissions granted", "count", added)
	}
	return nil
}

// Store answers "may this role do this?" from memory: a check runs on
// almost every request, so it must not cost a database query.
type Store struct {
	perms map[string][]string // role -> its permissions, sorted
}

// Load reads role_permissions into memory, once, at start (after Seeder
// made it match Matrix).
func Load(ctx context.Context, db *gorm.DB) (*Store, error) {
	var rows []grant
	if err := db.WithContext(ctx).Raw(grantsSQL).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("load permissions: %w", err)
	}
	s := &Store{perms: map[string][]string{}}
	for _, g := range rows {
		s.perms[g.Role] = append(s.perms[g.Role], g.Perm)
	}
	for _, p := range s.perms {
		slices.Sort(p)
	}
	return s, nil
}

// Can says whether role may do perm. An unknown role may do nothing.
func (s *Store) Can(role, perm string) bool {
	_, found := slices.BinarySearch(s.perms[role], perm)
	return found
}

// Permissions lists what role may do, sorted. Never nil, so it is [] in JSON.
func (s *Store) Permissions(role string) []string {
	return append([]string{}, s.perms[role]...)
}
