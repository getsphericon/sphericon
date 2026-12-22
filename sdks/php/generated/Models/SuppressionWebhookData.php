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
 * An effective transition in the Workspace's Suppression registry.
*/
class SuppressionWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SuppressionWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SuppressionWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SuppressionWebhookData {
        return new SuppressionWebhookData();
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
     * Gets the channel property value. A Channel a destination can be suppressed on
     * @return SuppressionChannel|null
    */
    public function getChannel(): ?SuppressionChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof SuppressionChannel) {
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(SuppressionChannel::class)),
            'origin' => fn(ParseNode $n) => $o->setOrigin($n->getEnumValue(SuppressionOrigin::class)),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getEnumValue(SuppressionReason::class)),
            'suppressionId' => fn(ParseNode $n) => $o->setSuppressionId($n->getStringValue()),
        ];
    }

    /**
     * Gets the origin property value. Who or what caused this transition.
     * @return SuppressionOrigin|null
    */
    public function getOrigin(): ?SuppressionOrigin {
        $val = $this->getBackingStore()->get('origin');
        if (is_null($val) || $val instanceof SuppressionOrigin) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'origin'");
    }

    /**
     * Gets the reason property value. Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
     * @return SuppressionReason|null
    */
    public function getReason(): ?SuppressionReason {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || $val instanceof SuppressionReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Gets the suppressionId property value. Shared by the addition and lift, including when the lift arrives first.
     * @return string|null
    */
    public function getSuppressionId(): ?string {
        $val = $this->getBackingStore()->get('suppressionId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'suppressionId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeEnumValue('origin', $this->getOrigin());
        $writer->writeEnumValue('reason', $this->getReason());
        $writer->writeStringValue('suppressionId', $this->getSuppressionId());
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
     * Sets the channel property value. A Channel a destination can be suppressed on
     * @param SuppressionChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?SuppressionChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the origin property value. Who or what caused this transition.
     * @param SuppressionOrigin|null $value Value to set for the origin property.
    */
    public function setOrigin(?SuppressionOrigin $value): void {
        $this->getBackingStore()->set('origin', $value);
    }

    /**
     * Sets the reason property value. Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
     * @param SuppressionReason|null $value Value to set for the reason property.
    */
    public function setReason(?SuppressionReason $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

    /**
     * Sets the suppressionId property value. Shared by the addition and lift, including when the lift arrives first.
     * @param string|null $value Value to set for the suppressionId property.
    */
    public function setSuppressionId(?string $value): void {
        $this->getBackingStore()->set('suppressionId', $value);
    }

}
