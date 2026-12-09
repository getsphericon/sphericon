<?php

namespace Sphericon\Generated\Contacts\Export;

/**
 * Export everything held about one contact as a streamed JSON download: thecontact, its custom fields, tags, visitors, all events, its opt-outs(unsubscribes, suppressions, confirmations) and delivery metadata. Renderedmessage bodies are not included. Identify the contact by exactly one of`id` or `email`.
*/
class ExportRequestBuilderPostQueryParameters 
{
    /**
     * @var string|null $email The contact's email address
    */
    public ?string $email = null;
    
    /**
     * @var string|null $id The contact's id
    */
    public ?string $id = null;
    
    /**
     * Instantiates a new ExportRequestBuilderPostQueryParameters and sets the default values.
     * @param string|null $email The contact's email address
     * @param string|null $id The contact's id
    */
    public function __construct(?string $email = null, ?string $id = null) {
        $this->email = $email;
        $this->id = $id;
    }

}
