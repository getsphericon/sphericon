<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
*/
class ContactErasureInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactErasureInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactErasureInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactErasureInput {
        return new ContactErasureInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the email property value. The email address to erase (also anonymizes delivery records to an address that never had a contact)
     * @return string|null
    */
    public function getEmail(): ?string {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'email' => fn(ParseNode $n) => $o->setEmail($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'visitorId' => fn(ParseNode $n) => $o->setVisitorId($n->getStringValue()),
            'visitorNamespace' => fn(ParseNode $n) => $o->setVisitorNamespace($n->getEnumValue(VisitorNamespace::class)),
        ];
    }

    /**
     * Gets the id property value. The contact's id
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the visitorId property value. The anonymous visitor id to erase: an anonymous visitor and its events
     * @return string|null
    */
    public function getVisitorId(): ?string {
        $val = $this->getBackingStore()->get('visitorId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorId'");
    }

    /**
     * Gets the visitorNamespace property value. Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
     * @return VisitorNamespace|null
    */
    public function getVisitorNamespace(): ?VisitorNamespace {
        $val = $this->getBackingStore()->get('visitorNamespace');
        if (is_null($val) || $val instanceof VisitorNamespace) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitorNamespace'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('email', $this->getEmail());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('visitorId', $this->getVisitorId());
        $writer->writeEnumValue('visitorNamespace', $this->getVisitorNamespace());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the email property value. The email address to erase (also anonymizes delivery records to an address that never had a contact)
     * @param string|null $value Value to set for the email property.
    */
    public function setEmail(?string $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the id property value. The contact's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the visitorId property value. The anonymous visitor id to erase: an anonymous visitor and its events
     * @param string|null $value Value to set for the visitorId property.
    */
    public function setVisitorId(?string $value): void {
        $this->getBackingStore()->set('visitorId', $value);
    }

    /**
     * Sets the visitorNamespace property value. Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
     * @param VisitorNamespace|null $value Value to set for the visitorNamespace property.
    */
    public function setVisitorNamespace(?VisitorNamespace $value): void {
        $this->getBackingStore()->set('visitorNamespace', $value);
    }

}
