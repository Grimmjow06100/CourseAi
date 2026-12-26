package com.courseai.api.catalog.controller;

import com.courseai.api.catalog.repository.MdxCatalogRepository;
import com.courseai.api.common.http.ApiException;

import java.time.Duration;

import org.springframework.http.CacheControl;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import tools.jackson.databind.JsonNode;

@RestController
@RequestMapping("/api/mdx-catalog")
class MdxCatalogController {

    private static final CacheControl IMMUTABLE = CacheControl.maxAge(Duration.ofDays(365)).cachePrivate().immutable();

    private final MdxCatalogRepository catalogs;

    MdxCatalogController(MdxCatalogRepository catalogs) {
        this.catalogs = catalogs;
    }

    @GetMapping("/{version}")
    ResponseEntity<JsonNode> catalog(@PathVariable int version) {
        var catalog = catalogs.published(version).orElseThrow(() -> ApiException.notFound("mdx catalog"));
        return ResponseEntity.ok().cacheControl(IMMUTABLE).body(catalog);
    }
}
