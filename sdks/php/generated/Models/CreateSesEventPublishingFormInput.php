<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * SES's event-publishing form as a create writes it
*/
class CreateSesEventPublishingFormInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateSesEventPublishingFormInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateSesEventPublishingFormInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateSesEventPublishingFormInput {
        return new CreateSesEventPublishingFormInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'form' => fn(ParseNode $n) => $o->setForm($n->getEnumValue(CreateSesEventPublishingFormInput_form::class)),
            'secret' => fn(ParseNode $n) => $o->setSecret($n->getStringValue()),
            'user' => fn(ParseNode $n) => $o->setUser($n->getStringValue()),
        ];
    }

    /**
     * Gets the form property value. The form property
     * @return CreateSesEventPublishingFormInput_form|null
    */
    public function getForm(): ?CreateSesEventPublishingFormInput_form {
        $val = $this->getBackingStore()->get('form');
        if (is_null($val) || $val instanceof CreateSesEventPublishingFormInput_form) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'form'");
    }

    /**
     * Gets the secret property value. The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it
     * @return string|null
    */
    public function getSecret(): ?string {
        $val = $this->getBackingStore()->get('secret');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secret'");
    }

    /**
     * Gets the user property value. The HTTP basic auth user name the sender posts with
     * @return string|null
    */
    public function getUser(): ?string {
        $val = $this->getBackingStore()->get('user');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'user'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('form', $this->getForm());
        $writer->writeStringValue('secret', $this->getSecret());
        $writer->writeStringValue('user', $this->getUser());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the form property value. The form property
     * @param CreateSesEventPublishingFormInput_form|null $value Value to set for the form property.
    */
    public function setForm(?CreateSesEventPublishingFormInput_form $value): void {
        $this->getBackingStore()->set('form', $value);
    }

    /**
     * Sets the secret property value. The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

    /**
     * Sets the user property value. The HTTP basic auth user name the sender posts with
     * @param string|null $value Value to set for the user property.
    */
    public function setUser(?string $value): void {
        $this->getBackingStore()->set('user', $value);
    }

}
