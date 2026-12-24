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
 * The Engagement tracking consent of one Destination on one Channel (ADR 0120)
*/
class EngagementTrackingConsent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingConsent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingConsent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingConsent {
        return new EngagementTrackingConsent();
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
     * Gets the capturedGrant property value. Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures
     * @return bool|null
    */
    public function getCapturedGrant(): ?bool {
        $val = $this->getBackingStore()->get('capturedGrant');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'capturedGrant'");
    }

    /**
     * Gets the channel property value. The Channel
     * @return EngagementTrackingChannel|null
    */
    public function getChannel(): ?EngagementTrackingChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof EngagementTrackingChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the destination property value. Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
     * @return string|null
    */
    public function getDestination(): ?string {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the effective property value. Whether the Destination's opens and clicks are tracked: what the consent says, else the Workspace's default
     * @return EngagementTrackingDecision|null
    */
    public function getEffective(): ?EngagementTrackingDecision {
        $val = $this->getBackingStore()->get('effective');
        if (is_null($val) || $val instanceof EngagementTrackingDecision) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'effective'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'capturedGrant' => fn(ParseNode $n) => $o->setCapturedGrant($n->getBooleanValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(EngagementTrackingChannel::class)),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'effective' => fn(ParseNode $n) => $o->setEffective($n->getEnumValue(EngagementTrackingDecision::class)),
            'provenance' => fn(ParseNode $n) => $o->setProvenance($n->getEnumValue(EngagementTrackingProvenance::class)),
            'state' => fn(ParseNode $n) => $o->setState($n->getEnumValue(EngagementTrackingReading::class)),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the provenance property value. Who recorded the consent; null while none is recorded
     * @return EngagementTrackingProvenance|null
    */
    public function getProvenance(): ?EngagementTrackingProvenance {
        $val = $this->getBackingStore()->get('provenance');
        if (is_null($val) || $val instanceof EngagementTrackingProvenance) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provenance'");
    }

    /**
     * Gets the state property value. The consent recorded, or `default` where none is
     * @return EngagementTrackingReading|null
    */
    public function getState(): ?EngagementTrackingReading {
        $val = $this->getBackingStore()->get('state');
        if (is_null($val) || $val instanceof EngagementTrackingReading) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'state'");
    }

    /**
     * Gets the updatedAt property value. When the consent last changed; null while none is recorded
     * @return Timestamp|null
    */
    public function getUpdatedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('capturedGrant', $this->getCapturedGrant());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeEnumValue('effective', $this->getEffective());
        $writer->writeEnumValue('provenance', $this->getProvenance());
        $writer->writeEnumValue('state', $this->getState());
        $writer->writeObjectValue('updatedAt', $this->getUpdatedAt());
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
     * Sets the capturedGrant property value. Whether a grant was given through a link of a Captured message: it then holds only for sends that a Test inbox captures
     * @param bool|null $value Value to set for the capturedGrant property.
    */
    public function setCapturedGrant(?bool $value): void {
        $this->getBackingStore()->set('capturedGrant', $value);
    }

    /**
     * Sets the channel property value. The Channel
     * @param EngagementTrackingChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?EngagementTrackingChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the destination property value. Normalized destination: the lower-cased email address on `email`, the number in E.164 on `sms`, the Telegram user id on `telegram`
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the effective property value. Whether the Destination's opens and clicks are tracked: what the consent says, else the Workspace's default
     * @param EngagementTrackingDecision|null $value Value to set for the effective property.
    */
    public function setEffective(?EngagementTrackingDecision $value): void {
        $this->getBackingStore()->set('effective', $value);
    }

    /**
     * Sets the provenance property value. Who recorded the consent; null while none is recorded
     * @param EngagementTrackingProvenance|null $value Value to set for the provenance property.
    */
    public function setProvenance(?EngagementTrackingProvenance $value): void {
        $this->getBackingStore()->set('provenance', $value);
    }

    /**
     * Sets the state property value. The consent recorded, or `default` where none is
     * @param EngagementTrackingReading|null $value Value to set for the state property.
    */
    public function setState(?EngagementTrackingReading $value): void {
        $this->getBackingStore()->set('state', $value);
    }

    /**
     * Sets the updatedAt property value. When the consent last changed; null while none is recorded
     * @param Timestamp|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
