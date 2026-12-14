<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Change a Sending domain. The domain name is immutable; changing the selector moves the DKIMrecord, so the domain becomes unverified until the new record is published. The app has nosuch edit yet, so this body is /api's own.
*/
class UpdateSendingDomainInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateSendingDomainInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateSendingDomainInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateSendingDomainInput {
        return new UpdateSendingDomainInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the defaultReplyTo property value. New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257).
     * @return EmailAddress|null
    */
    public function getDefaultReplyTo(): ?EmailAddress {
        $val = $this->getBackingStore()->get('defaultReplyTo');
        if (is_null($val) || $val instanceof EmailAddress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'defaultReplyTo'");
    }

    /**
     * Gets the dkimSelector property value. New DKIM selector
     * @return string|null
    */
    public function getDkimSelector(): ?string {
        $val = $this->getBackingStore()->get('dkimSelector');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dkimSelector'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'defaultReplyTo' => fn(ParseNode $n) => $o->setDefaultReplyTo($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'dkimSelector' => fn(ParseNode $n) => $o->setDkimSelector($n->getStringValue()),
        ];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('defaultReplyTo', $this->getDefaultReplyTo());
        $writer->writeStringValue('dkimSelector', $this->getDkimSelector());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the defaultReplyTo property value. New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257).
     * @param EmailAddress|null $value Value to set for the defaultReplyTo property.
    */
    public function setDefaultReplyTo(?EmailAddress $value): void {
        $this->getBackingStore()->set('defaultReplyTo', $value);
    }

    /**
     * Sets the dkimSelector property value. New DKIM selector
     * @param string|null $value Value to set for the dkimSelector property.
    */
    public function setDkimSelector(?string $value): void {
        $this->getBackingStore()->set('dkimSelector', $value);
    }

}
