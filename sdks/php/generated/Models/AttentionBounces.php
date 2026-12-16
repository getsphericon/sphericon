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
 * The hard bounces behind a Broadcast held for them (ADR 0269), as they stand when it is read
*/
class AttentionBounces implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttentionBounces and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttentionBounces
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttentionBounces {
        return new AttentionBounces();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'hardBounces' => fn(ParseNode $n) => $o->setHardBounces($n->getIntegerValue()),
            'left' => fn(ParseNode $n) => $o->setLeft($n->getIntegerValue()),
            'sent' => fn(ParseNode $n) => $o->setSent($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the hardBounces property value. The Broadcast's messages that bounced hard
     * @return int|null
    */
    public function getHardBounces(): ?int {
        $val = $this->getBackingStore()->get('hardBounces');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hardBounces'");
    }

    /**
     * Gets the left property value. The Recipients not sent to yet
     * @return int|null
    */
    public function getLeft(): ?int {
        $val = $this->getBackingStore()->get('left');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'left'");
    }

    /**
     * Gets the sent property value. The messages the Broadcast has sent
     * @return int|null
    */
    public function getSent(): ?int {
        $val = $this->getBackingStore()->get('sent');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sent'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('hardBounces', $this->getHardBounces());
        $writer->writeIntegerValue('left', $this->getLeft());
        $writer->writeIntegerValue('sent', $this->getSent());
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
     * Sets the hardBounces property value. The Broadcast's messages that bounced hard
     * @param int|null $value Value to set for the hardBounces property.
    */
    public function setHardBounces(?int $value): void {
        $this->getBackingStore()->set('hardBounces', $value);
    }

    /**
     * Sets the left property value. The Recipients not sent to yet
     * @param int|null $value Value to set for the left property.
    */
    public function setLeft(?int $value): void {
        $this->getBackingStore()->set('left', $value);
    }

    /**
     * Sets the sent property value. The messages the Broadcast has sent
     * @param int|null $value Value to set for the sent property.
    */
    public function setSent(?int $value): void {
        $this->getBackingStore()->set('sent', $value);
    }

}
