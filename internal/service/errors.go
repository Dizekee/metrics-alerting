package service

import "errors"

var (
    ErrEmptyMetricName = errors.New("metric name is required")
    ErrInvalidMetricType = errors.New("unknown metric type")
    ErrInvalidMetricValue = errors.New("invalid metric value")
    ErrMetricNotFound = errors.New("metric not found")
)