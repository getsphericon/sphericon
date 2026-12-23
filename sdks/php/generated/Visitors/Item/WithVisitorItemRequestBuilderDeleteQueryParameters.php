<?php

namespace Sphericon\Generated\Visitors\Item;

/**
 * Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
*/
class WithVisitorItemRequestBuilderDeleteQueryParameters 
{
    /**
     * @var string|null $visitorNamespace Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
    */
    public ?string $visitorNamespace = null;
    
    /**
     * Instantiates a new WithVisitorItemRequestBuilderDeleteQueryParameters and sets the default values.
     * @param string|null $visitorNamespace Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
    */
    public function __construct(?string $visitorNamespace = null) {
        $this->visitorNamespace = $visitorNamespace;
    }

}
