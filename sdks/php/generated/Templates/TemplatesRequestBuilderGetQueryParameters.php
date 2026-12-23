<?php

namespace Sphericon\Generated\Templates;

use Sphericon\Generated\Models\TemplatePurpose;

/**
 * List Templates, a page at a time, each without its document and style, which the get answers
*/
class TemplatesRequestBuilderGetQueryParameters 
{
    /**
     * @var int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
    */
    public ?int $pageSize = null;
    
    /**
     * @var array<TemplatePurpose> $purpose Keeps the templates made for any of these purposes; every purpose when absent
    */
    public array $purpose;
    
    /**
     * Instantiates a new TemplatesRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @param array<TemplatePurpose>|null $purpose Keeps the templates made for any of these purposes; every purpose when absent
    */
    public function __construct(?int $page = null, ?int $pageSize = null, ?array $purpose = null) {
        $this->page = $page;
        $this->pageSize = $pageSize;
        $this->purpose = $purpose?? [];
    }

}
