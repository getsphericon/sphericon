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
 * The Workspace's Send cap (ADR 0067): the most messages it may send per rolling 24 hours acrossall its Integrations, Transactional included. The platform sets it; the Workspace only reads it.Sends beyond it are deferred until the 24-hour window frees up, never refused; Transactional mailis never delayed. It is not a Provider limit, which each Integration sets for its own provideraccount.
*/
class SendCap implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendCap and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendCap
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendCap {
        return new SendCap();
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
            'perDay' => fn(ParseNode $n) => $o->setPerDay($n->getIntegerValue()),
            'sentLast24h' => fn(ParseNode $n) => $o->setSentLast24h($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the perDay property value. Messages per rolling 24 hours
     * @return int|null
    */
    public function getPerDay(): ?int {
        $val = $this->getBackingStore()->get('perDay');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'perDay'");
    }

    /**
     * Gets the sentLast24h property value. Messages the Workspace sent over the last 24 hours
     * @return int|null
    */
    public function getSentLast24h(): ?int {
        $val = $this->getBackingStore()->get('sentLast24h');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentLast24h'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('perDay', $this->getPerDay());
        $writer->writeIntegerValue('sentLast24h', $this->getSentLast24h());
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
     * Sets the perDay property value. Messages per rolling 24 hours
     * @param int|null $value Value to set for the perDay property.
    */
    public function setPerDay(?int $value): void {
        $this->getBackingStore()->set('perDay', $value);
    }

    /**
     * Sets the sentLast24h property value. Messages the Workspace sent over the last 24 hours
     * @param int|null $value Value to set for the sentLast24h property.
    */
    public function setSentLast24h(?int $value): void {
        $this->getBackingStore()->set('sentLast24h', $value);
    }

}
