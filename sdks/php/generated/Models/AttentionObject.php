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
 * The object that needs attention, by `type`.
*/
class AttentionObject implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttentionObject and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttentionObject
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttentionObject {
        return new AttentionObject();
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the Broadcast sends on.
     * @return BroadcastChannel|null
    */
    public function getChannel(): ?BroadcastChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof BroadcastChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(BroadcastChannel::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'inputId' => fn(ParseNode $n) => $o->setInputId($n->getStringValue()),
            'inputName' => fn(ParseNode $n) => $o->setInputName($n->getStringValue()),
            'platform' => fn(ParseNode $n) => $o->setPlatform($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(AttentionObject_type::class)),
        ];
    }

    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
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
     * Gets the inputId property value. The affected input's stable id.
     * @return string|null
    */
    public function getInputId(): ?string {
        $val = $this->getBackingStore()->get('inputId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'inputId'");
    }

    /**
     * Gets the inputName property value. The affected input's name.
     * @return string|null
    */
    public function getInputName(): ?string {
        $val = $this->getBackingStore()->get('inputName');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'inputName'");
    }

    /**
     * Gets the platform property value. The platform it receives from.
     * @return string|null
    */
    public function getPlatform(): ?string {
        $val = $this->getBackingStore()->get('platform');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'platform'");
    }

    /**
     * Gets the type property value. The type property
     * @return AttentionObject_type|null
    */
    public function getType(): ?AttentionObject_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof AttentionObject_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('inputId', $this->getInputId());
        $writer->writeStringValue('inputName', $this->getInputName());
        $writer->writeStringValue('platform', $this->getPlatform());
        $writer->writeEnumValue('type', $this->getType());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the Broadcast sends on.
     * @param BroadcastChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?BroadcastChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the inputId property value. The affected input's stable id.
     * @param string|null $value Value to set for the inputId property.
    */
    public function setInputId(?string $value): void {
        $this->getBackingStore()->set('inputId', $value);
    }

    /**
     * Sets the inputName property value. The affected input's name.
     * @param string|null $value Value to set for the inputName property.
    */
    public function setInputName(?string $value): void {
        $this->getBackingStore()->set('inputName', $value);
    }

    /**
     * Sets the platform property value. The platform it receives from.
     * @param string|null $value Value to set for the platform property.
    */
    public function setPlatform(?string $value): void {
        $this->getBackingStore()->set('platform', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param AttentionObject_type|null $value Value to set for the type property.
    */
    public function setType(?AttentionObject_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
