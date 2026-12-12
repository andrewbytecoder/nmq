package storage

import (
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"gorm.io/gorm"
)

// DeleteProductData deletes product-owned database rows through NCP's storage
// connection so callers never open or mutate dp.db independently.
func (s *Storage) DeleteProductData(productNames []string, deleteClusterState bool) ([]model.ProductInfo, error) {
	products := make([]model.ProductInfo, 0)
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if len(productNames) > 0 {
			if err := tx.Where("product_name IN ?", productNames).Find(&products).Error; err != nil {
				return fmt.Errorf("query products to delete: %w", err)
			}
		}
		for _, product := range products {
			if err := deleteProductRecords(tx, product); err != nil {
				return err
			}
		}
		if deleteClusterState {
			return deleteClusterRecords(tx)
		}
		return nil
	})
	return products, err
}

func deleteProductRecords(tx *gorm.DB, product model.ProductInfo) error {
	var topoIDs []int
	var podIDs []int
	removeVersions := false
	if tx.Migrator().HasTable(model.ProductVersionInfo{}) {
		var remaining int64
		if err := tx.Model(&model.ProductInfo{}).Where("product_type = ? AND product_id != ?", product.ProductType, product.ProductID).Count(&remaining).Error; err != nil {
			return fmt.Errorf("count remaining %s products: %w", product.ProductType, err)
		}
		removeVersions = remaining == 0
	}
	if tx.Migrator().HasTable(model.TopoInfo{}) {
		if err := tx.Model(&model.TopoInfo{}).Where("product_id = ?", product.ProductID).Pluck("id", &topoIDs).Error; err != nil {
			return fmt.Errorf("query topology ids for %s: %w", product.ProductName, err)
		}
		if err := tx.Model(&model.TopoInfo{}).Where("product_id = ? AND node_type = ?", product.ProductID, model.NodeTypePod).Pluck("id", &podIDs).Error; err != nil {
			return fmt.Errorf("query pod ids for %s: %w", product.ProductName, err)
		}
	}
	if tx.Migrator().HasTable(model.DeployPort{}) {
		query := tx.Where("namespace = ? OR namespace LIKE ?", product.ProductName, product.ProductName+"--%")
		if len(topoIDs) > 0 {
			query = tx.Where("namespace = ? OR namespace LIKE ? OR using_service_top_id IN ?", product.ProductName, product.ProductName+"--%", topoIDs)
		}
		if err := query.Delete(&model.DeployPort{}).Error; err != nil {
			return fmt.Errorf("delete deploy ports for %s: %w", product.ProductName, err)
		}
	}
	if len(podIDs) > 0 && tx.Migrator().HasTable(model.ServiceGroupMng{}) {
		if err := tx.Where("pod_id IN ?", podIDs).Delete(&model.ServiceGroupMng{}).Error; err != nil {
			return fmt.Errorf("delete service groups for %s: %w", product.ProductName, err)
		}
	}
	for _, deletion := range []struct {
		entity any
		where  string
		value  string
	}{
		{entity: &model.TopoInfo{}, where: "product_id = ?", value: product.ProductID},
		{entity: &model.CertInfo{}, where: "product_id = ?", value: product.ProductID},
		{entity: &model.ServiceGroupInfo{}, where: "product_id = ?", value: product.ProductID},
		{entity: &model.ExtendMenu{}, where: "product_id = ?", value: product.ProductID},
		{entity: &model.DeployFileInfo{}, where: "product_name = ?", value: product.ProductName},
		{entity: &model.ImagePublishCheckpoint{}, where: "product_id = ?", value: product.ProductID},
		{entity: &model.ProductInfo{}, where: "product_id = ?", value: product.ProductID},
	} {
		if !tx.Migrator().HasTable(deletion.entity) {
			continue
		}
		if err := tx.Where(deletion.where, deletion.value).Delete(deletion.entity).Error; err != nil {
			return fmt.Errorf("delete records for %s: %w", product.ProductName, err)
		}
	}

	if tx.Migrator().HasTable(model.ProductVersionInfo{}) {
		if removeVersions {
			if err := tx.Where("product_type = ?", product.ProductType).Delete(&model.ProductVersionInfo{}).Error; err != nil {
				return fmt.Errorf("delete product versions for %s: %w", product.ProductType, err)
			}
		}
	}
	return nil
}

func deleteClusterRecords(tx *gorm.DB) error {
	for _, entity := range []any{
		&model.ProductInfo{},
		&model.DeployIpInfo{},
		&model.ProductPkgInfo{},
		&model.ProductVersionInfo{},
		&model.DeployPort{},
		&model.DeployFileInfo{},
		&model.TopoInfo{},
		&model.ServiceGroupMng{},
		&model.ServiceGroupInfo{},
		&model.CertInfo{},
		&model.ExtendMenu{},
		&model.ConfigDataInfo{},
		&model.ImagePublishCheckpoint{},
	} {
		if !tx.Migrator().HasTable(entity) {
			continue
		}
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(entity).Error; err != nil {
			return fmt.Errorf("clear shared cluster table: %w", err)
		}
	}
	return nil
}
