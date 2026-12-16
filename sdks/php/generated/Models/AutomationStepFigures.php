<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The messages of one send Step, over every version that had it
*/
class AutomationStepFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationStepFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationStepFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationStepFigures {
        return new AutomationStepFigures();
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
            'figures' => fn(ParseNode $n) => $o->setFigures($n->getObjectValue([AutomationChannelFigures::class, 'createFromDiscriminatorValue'])),
            'revenuePerRecipient' => fn(ParseNode $n) => $o->setRevenuePerRecipient($n->getObjectValue([RevenuePerRecipient::class, 'createFromDiscriminatorValue'])),
            'sent' => fn(ParseNode $n) => $o->setSent($n->getIntegerValue()),
            'singleZone' => fn(ParseNode $n) => $o->setSingleZone($n->getIntegerValue()),
            'skipped' => fn(ParseNode $n) => $o->setSkipped($n->getIntegerValue()),
            'skippedByReason' => fn(ParseNode $n) => $o->setSkippedByReason($n->getCollectionOfObjectValues([SkippedReasonCount::class, 'createFromDiscriminatorValue'])),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
            'unconfirmed' => fn(ParseNode $n) => $o->setUnconfirmed($n->getIntegerValue()),
            'waitingByCause' => fn(ParseNode $n) => $o->setWaitingByCause($n->getCollectionOfObjectValues([DeferralCauseCount::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the figures property value. Delivery and engagement on the Step's Channel across its sending versions
     * @return AutomationChannelFigures|null
    */
    public function getFigures(): ?AutomationChannelFigures {
        $val = $this->getBackingStore()->get('figures');
        if (is_null($val) || $val instanceof AutomationChannelFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'figures'");
    }

    /**
     * Gets the revenuePerRecipient property value. The revenue of the Orders credited to clicks of the Step's messages over its tracked messages,over every version that had the Step (ADR 0191): every Automation credit names its Step, so theSteps' amounts and tracked messages add up to the automation's `revenuePerRecipient`
     * @return RevenuePerRecipient|null
    */
    public function getRevenuePerRecipient(): ?RevenuePerRecipient {
        $val = $this->getBackingStore()->get('revenuePerRecipient');
        if (is_null($val) || $val instanceof RevenuePerRecipient) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenuePerRecipient'");
    }

    /**
     * Gets the sent property value. Messages the provider accepted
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
     * Gets the singleZone property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): therecipient could be in one zone only. Zero on a Channel with no Sending window.
     * @return int|null
    */
    public function getSingleZone(): ?int {
        $val = $this->getBackingStore()->get('singleZone');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'singleZone'");
    }

    /**
     * Gets the skipped property value. Messages skipped: the contact had no address on the step's Channel, had opted out of it, orwas suppressed. The enrollment moved on to the next step.
     * @return int|null
    */
    public function getSkipped(): ?int {
        $val = $this->getBackingStore()->get('skipped');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skipped'");
    }

    /**
     * Gets the skippedByReason property value. The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in itsorder, one none was skipped for at zero; they add up to `skipped`
     * @return array<SkippedReasonCount>|null
    */
    public function getSkippedByReason(): ?array {
        $val = $this->getBackingStore()->get('skippedByReason');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SkippedReasonCount::class);
            /** @var array<SkippedReasonCount>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedByReason'");
    }

    /**
     * Gets the stepId property value. The Step's id, the same in every version
     * @return string|null
    */
    public function getStepId(): ?string {
        $val = $this->getBackingStore()->get('stepId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'stepId'");
    }

    /**
     * Gets the unconfirmed property value. Messages handed to the provider whose answer never came (ADR 0245): never sent again, and theenrollment moved on to the next step as after a sent one. Not in `sent`
     * @return int|null
    */
    public function getUnconfirmed(): ?int {
        $val = $this->getBackingStore()->get('unconfirmed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unconfirmed'");
    }

    /**
     * Gets the waitingByCause property value. The active enrollments standing on the Step whose send waits now, by the cause of its latestDeferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero
     * @return array<DeferralCauseCount>|null
    */
    public function getWaitingByCause(): ?array {
        $val = $this->getBackingStore()->get('waitingByCause');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, DeferralCauseCount::class);
            /** @var array<DeferralCauseCount>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitingByCause'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('figures', $this->getFigures());
        $writer->writeObjectValue('revenuePerRecipient', $this->getRevenuePerRecipient());
        $writer->writeIntegerValue('sent', $this->getSent());
        $writer->writeIntegerValue('singleZone', $this->getSingleZone());
        $writer->writeIntegerValue('skipped', $this->getSkipped());
        $writer->writeCollectionOfObjectValues('skippedByReason', $this->getSkippedByReason());
        $writer->writeStringValue('stepId', $this->getStepId());
        $writer->writeIntegerValue('unconfirmed', $this->getUnconfirmed());
        $writer->writeCollectionOfObjectValues('waitingByCause', $this->getWaitingByCause());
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
     * Sets the figures property value. Delivery and engagement on the Step's Channel across its sending versions
     * @param AutomationChannelFigures|null $value Value to set for the figures property.
    */
    public function setFigures(?AutomationChannelFigures $value): void {
        $this->getBackingStore()->set('figures', $value);
    }

    /**
     * Sets the revenuePerRecipient property value. The revenue of the Orders credited to clicks of the Step's messages over its tracked messages,over every version that had the Step (ADR 0191): every Automation credit names its Step, so theSteps' amounts and tracked messages add up to the automation's `revenuePerRecipient`
     * @param RevenuePerRecipient|null $value Value to set for the revenuePerRecipient property.
    */
    public function setRevenuePerRecipient(?RevenuePerRecipient $value): void {
        $this->getBackingStore()->set('revenuePerRecipient', $value);
    }

    /**
     * Sets the sent property value. Messages the provider accepted
     * @param int|null $value Value to set for the sent property.
    */
    public function setSent(?int $value): void {
        $this->getBackingStore()->set('sent', $value);
    }

    /**
     * Sets the singleZone property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): therecipient could be in one zone only. Zero on a Channel with no Sending window.
     * @param int|null $value Value to set for the singleZone property.
    */
    public function setSingleZone(?int $value): void {
        $this->getBackingStore()->set('singleZone', $value);
    }

    /**
     * Sets the skipped property value. Messages skipped: the contact had no address on the step's Channel, had opted out of it, orwas suppressed. The enrollment moved on to the next step.
     * @param int|null $value Value to set for the skipped property.
    */
    public function setSkipped(?int $value): void {
        $this->getBackingStore()->set('skipped', $value);
    }

    /**
     * Sets the skippedByReason property value. The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in itsorder, one none was skipped for at zero; they add up to `skipped`
     * @param array<SkippedReasonCount>|null $value Value to set for the skippedByReason property.
    */
    public function setSkippedByReason(?array $value): void {
        $this->getBackingStore()->set('skippedByReason', $value);
    }

    /**
     * Sets the stepId property value. The Step's id, the same in every version
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

    /**
     * Sets the unconfirmed property value. Messages handed to the provider whose answer never came (ADR 0245): never sent again, and theenrollment moved on to the next step as after a sent one. Not in `sent`
     * @param int|null $value Value to set for the unconfirmed property.
    */
    public function setUnconfirmed(?int $value): void {
        $this->getBackingStore()->set('unconfirmed', $value);
    }

    /**
     * Sets the waitingByCause property value. The active enrollments standing on the Step whose send waits now, by the cause of its latestDeferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero
     * @param array<DeferralCauseCount>|null $value Value to set for the waitingByCause property.
    */
    public function setWaitingByCause(?array $value): void {
        $this->getBackingStore()->set('waitingByCause', $value);
    }

}
