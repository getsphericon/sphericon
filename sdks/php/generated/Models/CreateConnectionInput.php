<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Authorize a Provider account and save its first sender in one write. Later senders of the account are added with `POST /integrations`.
*/
class CreateConnectionInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateConnectionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateConnectionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateConnectionInput {
        return new CreateConnectionInput();
    }

    /**
     * Gets the authorization property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @return ConnectionSettings|null
    */
    public function getAuthorization(): ?ConnectionSettings {
        $val = $this->getBackingStore()->get('authorization');
        if (is_null($val) || $val instanceof ConnectionSettings) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'authorization'");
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
            'authorization' => fn(ParseNode $n) => $o->setAuthorization($n->getObjectValue([ConnectionSettings::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'providerId' => fn(ParseNode $n) => $o->setProviderId($n->getStringValue()),
            'sender' => fn(ParseNode $n) => $o->setSender($n->getObjectValue([ConnectionFirstSenderInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the providerId property value. The providerId property
     * @return string|null
    */
    public function getProviderId(): ?string {
        $val = $this->getBackingStore()->get('providerId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerId'");
    }

    /**
     * Gets the sender property value. The first sender of a new account: a sender whose Connection is the account the request creates.
     * @return ConnectionFirstSenderInput|null
    */
    public function getSender(): ?ConnectionFirstSenderInput {
        $val = $this->getBackingStore()->get('sender');
        if (is_null($val) || $val instanceof ConnectionFirstSenderInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sender'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('authorization', $this->getAuthorization());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeStringValue('providerId', $this->getProviderId());
        $writer->writeObjectValue('sender', $this->getSender());
    }

    /**
     * Sets the authorization property value. Write-only account settings. Field names come from the installed Provider manifest.
     * @param ConnectionSettings|null $value Value to set for the authorization property.
    */
    public function setAuthorization(?ConnectionSettings $value): void {
        $this->getBackingStore()->set('authorization', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the providerId property value. The providerId property
     * @param string|null $value Value to set for the providerId property.
    */
    public function setProviderId(?string $value): void {
        $this->getBackingStore()->set('providerId', $value);
    }

    /**
     * Sets the sender property value. The first sender of a new account: a sender whose Connection is the account the request creates.
     * @param ConnectionFirstSenderInput|null $value Value to set for the sender property.
    */
    public function setSender(?ConnectionFirstSenderInput $value): void {
        $this->getBackingStore()->set('sender', $value);
    }

}
