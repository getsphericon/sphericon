<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Provider config as returned, discriminated by `kind`. Secrets are omitted.
*/
class IntegrationConfig implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new IntegrationConfig and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return IntegrationConfig
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): IntegrationConfig {
        return new IntegrationConfig();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the address property value. The address the sender is shown by: the value of the use schema's field annotated `x-identity`.
     * @return string|null
    */
    public function getAddress(): ?string {
        $val = $this->getBackingStore()->get('address');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'address'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the callbackSetup property value. How an SMS sender's callbacks reach the Integration's hook; absent for a sender of another Channel.
     * @return CallbackSetup|null
    */
    public function getCallbackSetup(): ?CallbackSetup {
        $val = $this->getBackingStore()->get('callbackSetup');
        if (is_null($val) || $val instanceof CallbackSetup) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'callbackSetup'");
    }

    /**
     * Gets the channel property value. The Channel the sender sends on.
     * @return IntegrationChannel|null
    */
    public function getChannel(): ?IntegrationChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof IntegrationChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the connectionId property value. The Connection the sender sends through.
     * @return string|null
    */
    public function getConnectionId(): ?string {
        $val = $this->getBackingStore()->get('connectionId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectionId'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'address' => fn(ParseNode $n) => $o->setAddress($n->getStringValue()),
            'callbackSetup' => fn(ParseNode $n) => $o->setCallbackSetup($n->getEnumValue(CallbackSetup::class)),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(IntegrationChannel::class)),
            'connectionId' => fn(ParseNode $n) => $o->setConnectionId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(IntegrationConfig_kind::class)),
            'providerId' => fn(ParseNode $n) => $o->setProviderId($n->getStringValue()),
            'values' => fn(ParseNode $n) => $o->setValues($n->getObjectValue([SenderValues::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return IntegrationConfig_kind|null
    */
    public function getKind(): ?IntegrationConfig_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof IntegrationConfig_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the providerId property value. The Provider's id, as the provider catalog names it.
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
     * Gets the values property value. The sender's fields, each a string, as the use schema for the Channel's Capability describes them. A refused value is reported at `config.values.<property>`. A read leaves out the secrets (`writeOnly` in the schema); an edit that leaves one blank keeps the saved one.
     * @return SenderValues|null
    */
    public function getValues(): ?SenderValues {
        $val = $this->getBackingStore()->get('values');
        if (is_null($val) || $val instanceof SenderValues) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'values'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('address', $this->getAddress());
        $writer->writeEnumValue('callbackSetup', $this->getCallbackSetup());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('connectionId', $this->getConnectionId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('providerId', $this->getProviderId());
        $writer->writeObjectValue('values', $this->getValues());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the address property value. The address the sender is shown by: the value of the use schema's field annotated `x-identity`.
     * @param string|null $value Value to set for the address property.
    */
    public function setAddress(?string $value): void {
        $this->getBackingStore()->set('address', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the callbackSetup property value. How an SMS sender's callbacks reach the Integration's hook; absent for a sender of another Channel.
     * @param CallbackSetup|null $value Value to set for the callbackSetup property.
    */
    public function setCallbackSetup(?CallbackSetup $value): void {
        $this->getBackingStore()->set('callbackSetup', $value);
    }

    /**
     * Sets the channel property value. The Channel the sender sends on.
     * @param IntegrationChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?IntegrationChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the connectionId property value. The Connection the sender sends through.
     * @param string|null $value Value to set for the connectionId property.
    */
    public function setConnectionId(?string $value): void {
        $this->getBackingStore()->set('connectionId', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param IntegrationConfig_kind|null $value Value to set for the kind property.
    */
    public function setKind(?IntegrationConfig_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the providerId property value. The Provider's id, as the provider catalog names it.
     * @param string|null $value Value to set for the providerId property.
    */
    public function setProviderId(?string $value): void {
        $this->getBackingStore()->set('providerId', $value);
    }

    /**
     * Sets the values property value. The sender's fields, each a string, as the use schema for the Channel's Capability describes them. A refused value is reported at `config.values.<property>`. A read leaves out the secrets (`writeOnly` in the schema); an edit that leaves one blank keeps the saved one.
     * @param SenderValues|null $value Value to set for the values property.
    */
    public function setValues(?SenderValues $value): void {
        $this->getBackingStore()->set('values', $value);
    }

}
