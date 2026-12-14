<?php

namespace Sphericon\Generated\Templates;

use Sphericon\Generated\Models\TemplatePurpose;

/**
 * List resources, newest first, a page at a time (ADR 0222)
*/
class TemplatesRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public ?int $limit = null;
    
    /**
     * @var array<TemplatePurpose> $purpose Keeps the templates made for any of these purposes; every purpose when absent
    */
    public array $purpose;
    
    /**
     * Instantiates a new TemplatesRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @param array<TemplatePurpose>|null $purpose Keeps the templates made for any of these purposes; every purpose when absent
    */
    public function __construct(?string $cursor = null, ?int $limit = null, ?array $purpose = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
        $this->purpose = $purpose?? [];
    }

}
