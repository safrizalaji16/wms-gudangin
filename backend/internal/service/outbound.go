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

type outboundService struct {
	outboundRepo domain.OutboundRepository
}

func NewOutboundService(outboundRepo domain.OutboundRepository) domain.OutboundService {
	return &outboundService{outboundRepo: outboundRepo}
}

// ====================================
// LIST HEADER
// ====================================
func (s outboundService) Index(ctx context.Context) ([]dto.OutboundHeaderData, error) {
	headers, err := s.outboundRepo.GetAllHeader(ctx)
	if err != nil {
		return nil, err
	}

	var result []dto.OutboundHeaderData

	for _, h := range headers {

		details, _ := s.outboundRepo.GetDetailsByHeaderID(ctx, h.TrxOutPK)

		var detailData []dto.OutboundDetailData
		for _, d := range details {
			detailData = append(detailData, dto.OutboundDetailData{
				TrxOutDPK:        d.TrxOutDPK,
				TrxOutIDF:        d.TrxOutIDF,
				TrxOutDProductID: d.TrxOutDProductID,
				TrxOutDQtyDus:    d.TrxOutDQtyDus,
				TrxOutDQtyPcs:    d.TrxOutDQtyPcs,
				CreatedAt:        d.CreatedAt,
				UpdatedAt:        d.UpdatedAt,
			})
		}

		result = append(result, dto.OutboundHeaderData{
			TrxOutPK:      h.TrxOutPK,
			TrxOutNo:      h.TrxOutNo,
			WhsID:         h.WhsID,
			TrxOutDate:    h.TrxOutDate,
			TrxOutSupplID: h.TrxOutSupplID,
			TrxOutNotes:   h.TrxOutNotes,
			CreatedAt:     h.CreatedAt,
			UpdatedAt:     h.UpdatedAt,
			Details:       detailData,
		})
	}

	return result, nil
}

// ====================================
// SHOW HEADER BY ID
// ====================================
func (s outboundService) Show(ctx context.Context, id string) (dto.OutboundHeaderData, error) {
	header, err := s.outboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return dto.OutboundHeaderData{}, err
	}
	if header.TrxOutPK == "" {
		return dto.OutboundHeaderData{}, errors.New("Data not found")
	}

	details, _ := s.outboundRepo.GetDetailsByHeaderID(ctx, id)

	var detailData []dto.OutboundDetailData
	for _, d := range details {
		detailData = append(detailData, dto.OutboundDetailData{
			TrxOutDPK:        d.TrxOutDPK,
			TrxOutIDF:        d.TrxOutIDF,
			TrxOutDProductID: d.TrxOutDProductID,
			TrxOutDQtyDus:    d.TrxOutDQtyDus,
			TrxOutDQtyPcs:    d.TrxOutDQtyPcs,
			CreatedAt:        d.CreatedAt,
			UpdatedAt:        d.UpdatedAt,
		})
	}

	return dto.OutboundHeaderData{
		TrxOutPK:      header.TrxOutPK,
		TrxOutNo:      header.TrxOutNo,
		WhsID:         header.WhsID,
		TrxOutDate:    header.TrxOutDate,
		TrxOutSupplID: header.TrxOutSupplID,
		TrxOutNotes:   header.TrxOutNotes,
		CreatedAt:     header.CreatedAt,
		UpdatedAt:     header.UpdatedAt,
		Details:       detailData,
	}, nil
}

// ====================================
// CREATE OUTBOUND (HEADER + DETAIL)
// ====================================
func (s outboundService) Create(ctx context.Context, req dto.CreateOutboundRequest) error {

	headerID := uuid.NewString()

	header := domain.OutboundHeader{
		TrxOutPK:      headerID,
		TrxOutNo:      req.TrxOutNo,
		WhsID:         req.WhsID,
		TrxOutDate:    sql.NullTime{Valid: true, Time: parseDate(req.TrxOutDate)},
		TrxOutSupplID: req.TrxOutSupplID,
		TrxOutNotes:   req.TrxOutNotes,
		CreatedAt:     sql.NullTime{Valid: true, Time: time.Now()},
		UpdatedAt:     sql.NullTime{Valid: true, Time: time.Now()},
	}

	err := s.outboundRepo.CreateHeader(ctx, &header)
	if err != nil {
		return err
	}

	for _, item := range req.Details {
		detail := domain.OutboundDetail{
			TrxOutDPK:        uuid.NewString(),
			TrxOutIDF:        headerID,
			TrxOutDProductID: item.TrxOutDProductID,
			TrxOutDQtyDus:    item.TrxOutDQtyDus,
			TrxOutDQtyPcs:    item.TrxOutDQtyPcs,
			CreatedAt:        sql.NullTime{Valid: true, Time: time.Now()},
			UpdatedAt:        sql.NullTime{Valid: true, Time: time.Now()},
		}

		err := s.outboundRepo.CreateDetail(ctx, &detail)
		if err != nil {
			return err
		}
	}

	return nil
}

// ====================================
// DELETE
// ====================================
func (s outboundService) Delete(ctx context.Context, id string) error {
	exist, err := s.outboundRepo.GetHeaderByID(ctx, id)
	if err != nil {
		return err
	}
	if exist.TrxOutPK == "" {
		return errors.New("Data not found")
	}
	return s.outboundRepo.DeleteHeader(ctx, id)
}
