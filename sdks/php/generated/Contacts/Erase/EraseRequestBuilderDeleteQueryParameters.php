<?php

namespace Sphericon\Generated\Contacts\Erase;

/**
 * Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
*/
class EraseRequestBuilderDeleteQueryParameters 
{
    /**
     * @var string|null $email The email address to erase
    */
    public ?string $email = null;
    
    /**
     * @var string|null $visitorId The anonymous visitor id to erase
    */
    public ?string $visitorId = null;
    
    /**
     * Instantiates a new EraseRequestBuilderDeleteQueryParameters and sets the default values.
     * @param string|null $email The email address to erase
     * @param string|null $visitorId The anonymous visitor id to erase
    */
    public function __construct(?string $email = null, ?string $visitorId = null) {
        $this->email = $email;
        $this->visitorId = $visitorId;
    }

}
