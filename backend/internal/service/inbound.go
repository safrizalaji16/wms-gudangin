package service

import (
	"backend/domain"
	"backend/dto"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

type inboundService struct {
	inboundRepo domain.InboundRepository
}

func NewInboundService(inboundRepo domain.InboundRepository) domain.InboundService {
	return &inboundService{inboundRepo: inboundRepo}
}

// ====================================
// LIST HEADER
// ====================================
func (s inboundService) Index(ctx context.Context) ([]dto.InboundHeaderData, error) {
	headers, err := s.inboundRepo.GetAllHeader(ctx)
	if err != nil {
		return nil, err
	}

	var result []dto.InboundHeaderData

	for _, h := range headers {

		// get details
		details, _ := s.inboundRepo.GetDetailsByHeaderID(ctx, h.TrxInPK)

		var detailData []dto.InboundDetailData
		for _, d := range details {
			detailData = append(detailData, dto.InboundDetailData{
				TrxInDPK:        d.TrxInDPK,
				TrxInIDF:        d.TrxInIDF,
				TrxInDProductID: d.TrxInDProductID,
				TrxInDQtyDus:    d.TrxInDQtyDus,
				TrxInDQtyPcs:    d.TrxInDQtyPcs,
				CreatedAt:       d.CreatedAt,
				UpdatedAt:       d.UpdatedAt,
			})
		}

		result = append(result, dto.InboundHeaderData{
			TrxInPK:      h.TrxInPK,
			TrxInNo:      h.TrxInNo,
			WhsID:        h.WhsID,
			TrxInDate:    h.TrxInDate,
			TrxInSupplID: h.TrxInSupplID,
			TrxInNotes:   h.TrxInNotes,
			CreatedAt:    h.CreatedAt,
			UpdatedAt:    h.UpdatedAt,
			Details:      detailData,
		})
	}

	return result, nil
}

// ====================================
// SHOW HEADER BY ID
// ====================================
func (s inboundService) Show(ctx context.Context, id string) (dto.InboundHeaderData, error) {
	header, err := s.inboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return dto.InboundHeaderData{}, err
	}
	if header.TrxInPK == "" {
		return dto.InboundHeaderData{}, errors.New("Data not found")
	}

	// get details
	details, _ := s.inboundRepo.GetDetailsByHeaderID(ctx, id)

	var detailData []dto.InboundDetailData
	for _, d := range details {
		detailData = append(detailData, dto.InboundDetailData{
			TrxInDPK:        d.TrxInDPK,
			TrxInIDF:        d.TrxInIDF,
			TrxInDProductID: d.TrxInDProductID,
			TrxInDQtyDus:    d.TrxInDQtyDus,
			TrxInDQtyPcs:    d.TrxInDQtyPcs,
			CreatedAt:       d.CreatedAt,
			UpdatedAt:       d.UpdatedAt,
		})
	}

	return dto.InboundHeaderData{
		TrxInPK:      header.TrxInPK,
		TrxInNo:      header.TrxInNo,
		WhsID:        header.WhsID,
		TrxInDate:    header.TrxInDate,
		TrxInSupplID: header.TrxInSupplID,
		TrxInNotes:   header.TrxInNotes,
		CreatedAt:    header.CreatedAt,
		UpdatedAt:    header.UpdatedAt,
		Details:      detailData,
	}, nil
}

// ====================================
// CREATE INBOUND (HEADER + DETAIL)
// ====================================
func (s inboundService) Create(ctx context.Context, req dto.CreateInboundRequest) error {

	headerID := uuid.NewString()

	header := domain.InboundHeader{
		TrxInPK:      headerID,
		TrxInNo:      req.TrxInNo,
		WhsID:        req.WhsID,
		TrxInDate:    sql.NullTime{Valid: true, Time: parseDate(req.TrxInDate)},
		TrxInSupplID: req.TrxInSupplID,
		TrxInNotes:   req.TrxInNotes,
		CreatedAt:    sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:    sql.NullTime{Valid: true, Time: time.Now()},
	}

	// create header
	err := s.inboundRepo.CreateHeader(ctx, &header)
	if err != nil {
		return err
	}

	// create details
	for _, item := range req.Details {
		detail := domain.InboundDetail{
			TrxInDPK:        uuid.NewString(),
			TrxInIDF:        headerID,
			TrxInDProductID: item.TrxInDProductID,
			TrxInDQtyDus:    item.TrxInDQtyDus,
			TrxInDQtyPcs:    item.TrxInDQtyPcs,
			CreatedAt:       sql.NullTime{Valid: true, Time: time.Now()},
			UpdatedAt:       sql.NullTime{Valid: true, Time: time.Now()},
		}

		err := s.inboundRepo.CreateDetail(ctx, &detail)
		if err != nil {
			return err
		}
	}

	return nil
}

// ====================================
// DELETE
// ====================================
func (s inboundService) Delete(ctx context.Context, id string) error {
	exist, err := s.inboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return err
	}
	if exist.TrxInPK == "" {
		return errors.New("Data not found")
	}
	return s.inboundRepo.DeleteHeader(ctx, id)
}

// helper parse date
func parseDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}
