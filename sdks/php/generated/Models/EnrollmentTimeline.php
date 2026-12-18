<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * An Enrollment's recorded path and final state.
*/
class EnrollmentTimeline implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EnrollmentTimeline and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EnrollmentTimeline
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EnrollmentTimeline {
        return new EnrollmentTimeline();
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
     * Gets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @return string|null
    */
    public function getDecidingAction(): ?string {
        $val = $this->getBackingStore()->get('decidingAction');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'decidingAction'");
    }

    /**
     * Gets the endedAt property value. The endedAt property
     * @return DateTime|null
    */
    public function getEndedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('endedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endedAt'");
    }

    /**
     * Gets the exitReason property value. Why an exited Enrollment stopped.
     * @return EnrollmentExitReason|null
    */
    public function getExitReason(): ?EnrollmentExitReason {
        $val = $this->getBackingStore()->get('exitReason');
        if (is_null($val) || $val instanceof EnrollmentExitReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'exitReason'");
    }

    /**
     * Gets the failure property value. The failure category and any diagnostics from its HTTP Step.
     * @return EnrollmentFailure|null
    */
    public function getFailure(): ?EnrollmentFailure {
        $val = $this->getBackingStore()->get('failure');
        if (is_null($val) || $val instanceof EnrollmentFailure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failure'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'decidingAction' => fn(ParseNode $n) => $o->setDecidingAction($n->getStringValue()),
            'endedAt' => fn(ParseNode $n) => $o->setEndedAt($n->getDateTimeValue()),
            'exitReason' => fn(ParseNode $n) => $o->setExitReason($n->getEnumValue(EnrollmentExitReason::class)),
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getObjectValue([EnrollmentFailure::class, 'createFromDiscriminatorValue'])),
            'keyValue' => fn(ParseNode $n) => $o->setKeyValue($n->getStringValue()),
            'progressState' => fn(ParseNode $n) => $o->setProgressState($n->getEnumValue(EnrollmentProgressState::class)),
            'timeline' => fn(ParseNode $n) => $o->setTimeline($n->getCollectionOfObjectValues([EnrollmentTimelineStep::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the keyValue property value. The keyValue property
     * @return string|null
    */
    public function getKeyValue(): ?string {
        $val = $this->getBackingStore()->get('keyValue');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'keyValue'");
    }

    /**
     * Gets the progressState property value. Where a Contact is in an Automation
     * @return EnrollmentProgressState|null
    */
    public function getProgressState(): ?EnrollmentProgressState {
        $val = $this->getBackingStore()->get('progressState');
        if (is_null($val) || $val instanceof EnrollmentProgressState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'progressState'");
    }

    /**
     * Gets the timeline property value. The timeline property
     * @return array<EnrollmentTimelineStep>|null
    */
    public function getTimeline(): ?array {
        $val = $this->getBackingStore()->get('timeline');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EnrollmentTimelineStep::class);
            /** @var array<EnrollmentTimelineStep>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timeline'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('decidingAction', $this->getDecidingAction());
        $writer->writeDateTimeValue('endedAt', $this->getEndedAt());
        $writer->writeEnumValue('exitReason', $this->getExitReason());
        $writer->writeObjectValue('failure', $this->getFailure());
        $writer->writeStringValue('keyValue', $this->getKeyValue());
        $writer->writeEnumValue('progressState', $this->getProgressState());
        $writer->writeCollectionOfObjectValues('timeline', $this->getTimeline());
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
     * Sets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @param string|null $value Value to set for the decidingAction property.
    */
    public function setDecidingAction(?string $value): void {
        $this->getBackingStore()->set('decidingAction', $value);
    }

    /**
     * Sets the endedAt property value. The endedAt property
     * @param DateTime|null $value Value to set for the endedAt property.
    */
    public function setEndedAt(?DateTime $value): void {
        $this->getBackingStore()->set('endedAt', $value);
    }

    /**
     * Sets the exitReason property value. Why an exited Enrollment stopped.
     * @param EnrollmentExitReason|null $value Value to set for the exitReason property.
    */
    public function setExitReason(?EnrollmentExitReason $value): void {
        $this->getBackingStore()->set('exitReason', $value);
    }

    /**
     * Sets the failure property value. The failure category and any diagnostics from its HTTP Step.
     * @param EnrollmentFailure|null $value Value to set for the failure property.
    */
    public function setFailure(?EnrollmentFailure $value): void {
        $this->getBackingStore()->set('failure', $value);
    }

    /**
     * Sets the keyValue property value. The keyValue property
     * @param string|null $value Value to set for the keyValue property.
    */
    public function setKeyValue(?string $value): void {
        $this->getBackingStore()->set('keyValue', $value);
    }

    /**
     * Sets the progressState property value. Where a Contact is in an Automation
     * @param EnrollmentProgressState|null $value Value to set for the progressState property.
    */
    public function setProgressState(?EnrollmentProgressState $value): void {
        $this->getBackingStore()->set('progressState', $value);
    }

    /**
     * Sets the timeline property value. The timeline property
     * @param array<EnrollmentTimelineStep>|null $value Value to set for the timeline property.
    */
    public function setTimeline(?array $value): void {
        $this->getBackingStore()->set('timeline', $value);
    }

}
