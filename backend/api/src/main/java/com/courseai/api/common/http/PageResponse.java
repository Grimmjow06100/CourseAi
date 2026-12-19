package com.courseai.api.common.http;

import java.util.List;

public record PageResponse<T>(List<T> items, int page, int pageSize, long totalItems, long totalPages,
                              boolean hasNext, boolean hasPrevious) {

    public record Pagination(int page, int size) {
        public Pagination {
            if (page < 1 || size < 1) {
                throw ApiException.badRequest("page and pageSize must be positive");
            }
            size = Math.min(100, size);
        }

        public long offset() {
            return (long) (page - 1) * size;
        }

        public <T> PageResponse<T> result(List<T> items, long total) {
            long pages = (total + size - 1) / size;
            return new PageResponse<>(items, page, size, total, pages, page < pages, page > 1);
        }
    }
}
