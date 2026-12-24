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
 * What a Channel sent, by what asked for it
*/
class AnalyticsSurfaces implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsSurfaces and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsSurfaces
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsSurfaces {
        return new AnalyticsSurfaces();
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
     * Gets the automation property value. The automation property
     * @return int|null
    */
    public function getAutomation(): ?int {
        $val = $this->getBackingStore()->get('automation');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automation'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the broadcast property value. The broadcast property
     * @return int|null
    */
    public function getBroadcast(): ?int {
        $val = $this->getBackingStore()->get('broadcast');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcast'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automation' => fn(ParseNode $n) => $o->setAutomation($n->getIntegerValue()),
            'broadcast' => fn(ParseNode $n) => $o->setBroadcast($n->getIntegerValue()),
            'transactional' => fn(ParseNode $n) => $o->setTransactional($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the transactional property value. The transactional property
     * @return int|null
    */
    public function getTransactional(): ?int {
        $val = $this->getBackingStore()->get('transactional');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'transactional'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('automation', $this->getAutomation());
        $writer->writeIntegerValue('broadcast', $this->getBroadcast());
        $writer->writeIntegerValue('transactional', $this->getTransactional());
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
     * Sets the automation property value. The automation property
     * @param int|null $value Value to set for the automation property.
    */
    public function setAutomation(?int $value): void {
        $this->getBackingStore()->set('automation', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the broadcast property value. The broadcast property
     * @param int|null $value Value to set for the broadcast property.
    */
    public function setBroadcast(?int $value): void {
        $this->getBackingStore()->set('broadcast', $value);
    }

    /**
     * Sets the transactional property value. The transactional property
     * @param int|null $value Value to set for the transactional property.
    */
    public function setTransactional(?int $value): void {
        $this->getBackingStore()->set('transactional', $value);
    }

}
