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
 * A Step the Enrollment reached, in the order it reached it.
*/
class EnrollmentTimelineStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EnrollmentTimelineStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EnrollmentTimelineStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EnrollmentTimelineStep {
        return new EnrollmentTimelineStep();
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
     * Gets the branchOutcomes property value. The truth of each Branch Condition, keyed by path ID.
     * @return EnrollmentTimelineStep_branchOutcomes|null
    */
    public function getBranchOutcomes(): ?EnrollmentTimelineStep_branchOutcomes {
        $val = $this->getBackingStore()->get('branchOutcomes');
        if (is_null($val) || $val instanceof EnrollmentTimelineStep_branchOutcomes) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'branchOutcomes'");
    }

    /**
     * Gets the deferralCause property value. What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
     * @return DeferralCause|null
    */
    public function getDeferralCause(): ?DeferralCause {
        $val = $this->getBackingStore()->get('deferralCause');
        if (is_null($val) || $val instanceof DeferralCause) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deferralCause'");
    }

    /**
     * Gets the deferredSince property value. The deferredSince property
     * @return DateTime|null
    */
    public function getDeferredSince(): ?DateTime {
        $val = $this->getBackingStore()->get('deferredSince');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deferredSince'");
    }

    /**
     * Gets the dueAt property value. The dueAt property
     * @return DateTime|null
    */
    public function getDueAt(): ?DateTime {
        $val = $this->getBackingStore()->get('dueAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dueAt'");
    }

    /**
     * Gets the entryVerdict property value. The entryVerdict property
     * @return string|null
    */
    public function getEntryVerdict(): ?string {
        $val = $this->getBackingStore()->get('entryVerdict');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'entryVerdict'");
    }

    /**
     * Gets the field property value. The field property
     * @return string|null
    */
    public function getField(): ?string {
        $val = $this->getBackingStore()->get('field');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'field'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'branchOutcomes' => fn(ParseNode $n) => $o->setBranchOutcomes($n->getObjectValue([EnrollmentTimelineStep_branchOutcomes::class, 'createFromDiscriminatorValue'])),
            'deferralCause' => fn(ParseNode $n) => $o->setDeferralCause($n->getEnumValue(DeferralCause::class)),
            'deferredSince' => fn(ParseNode $n) => $o->setDeferredSince($n->getDateTimeValue()),
            'dueAt' => fn(ParseNode $n) => $o->setDueAt($n->getDateTimeValue()),
            'entryVerdict' => fn(ParseNode $n) => $o->setEntryVerdict($n->getStringValue()),
            'field' => fn(ParseNode $n) => $o->setField($n->getStringValue()),
            'fieldValue' => fn(ParseNode $n) => $o->setFieldValue($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'httpStatus' => fn(ParseNode $n) => $o->setHttpStatus($n->getIntegerValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getStringValue()),
            'leftAt' => fn(ParseNode $n) => $o->setLeftAt($n->getDateTimeValue()),
            'notification' => fn(ParseNode $n) => $o->setNotification($n->getStringValue()),
            'outcome' => fn(ParseNode $n) => $o->setOutcome($n->getStringValue()),
            'pathId' => fn(ParseNode $n) => $o->setPathId($n->getStringValue()),
            'reachedAt' => fn(ParseNode $n) => $o->setReachedAt($n->getDateTimeValue()),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getStringValue()),
            'recipientIds' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setRecipientIds($val);
            },
            'retryAt' => fn(ParseNode $n) => $o->setRetryAt($n->getDateTimeValue()),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
            'targetAutomationId' => fn(ParseNode $n) => $o->setTargetAutomationId($n->getStringValue()),
            'wentOn' => fn(ParseNode $n) => $o->setWentOn($n->getStringValue()),
        ];
    }

    /**
     * Gets the fieldValue property value. A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface's Go code has one type forit rather than one per field.
     * @return JsonObject|null
    */
    public function getFieldValue(): ?JsonObject {
        $val = $this->getBackingStore()->get('fieldValue');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fieldValue'");
    }

    /**
     * Gets the httpStatus property value. The httpStatus property
     * @return int|null
    */
    public function getHttpStatus(): ?int {
        $val = $this->getBackingStore()->get('httpStatus');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpStatus'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return string|null
    */
    public function getKind(): ?string {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the leftAt property value. The leftAt property
     * @return DateTime|null
    */
    public function getLeftAt(): ?DateTime {
        $val = $this->getBackingStore()->get('leftAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'leftAt'");
    }

    /**
     * Gets the notification property value. The notification property
     * @return string|null
    */
    public function getNotification(): ?string {
        $val = $this->getBackingStore()->get('notification');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notification'");
    }

    /**
     * Gets the outcome property value. The outcome property
     * @return string|null
    */
    public function getOutcome(): ?string {
        $val = $this->getBackingStore()->get('outcome');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outcome'");
    }

    /**
     * Gets the pathId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @return string|null
    */
    public function getPathId(): ?string {
        $val = $this->getBackingStore()->get('pathId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'pathId'");
    }

    /**
     * Gets the reachedAt property value. The reachedAt property
     * @return DateTime|null
    */
    public function getReachedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('reachedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reachedAt'");
    }

    /**
     * Gets the reason property value. The reason property
     * @return string|null
    */
    public function getReason(): ?string {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Gets the recipientIds property value. The recipientIds property
     * @return array<string>|null
    */
    public function getRecipientIds(): ?array {
        $val = $this->getBackingStore()->get('recipientIds');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipientIds'");
    }

    /**
     * Gets the retryAt property value. The retryAt property
     * @return DateTime|null
    */
    public function getRetryAt(): ?DateTime {
        $val = $this->getBackingStore()->get('retryAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'retryAt'");
    }

    /**
     * Gets the stepId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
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
     * Gets the targetAutomationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getTargetAutomationId(): ?string {
        $val = $this->getBackingStore()->get('targetAutomationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'targetAutomationId'");
    }

    /**
     * Gets the wentOn property value. Why a Wait until advanced immediately.
     * @return string|null
    */
    public function getWentOn(): ?string {
        $val = $this->getBackingStore()->get('wentOn');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'wentOn'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('branchOutcomes', $this->getBranchOutcomes());
        $writer->writeEnumValue('deferralCause', $this->getDeferralCause());
        $writer->writeDateTimeValue('deferredSince', $this->getDeferredSince());
        $writer->writeDateTimeValue('dueAt', $this->getDueAt());
        $writer->writeStringValue('entryVerdict', $this->getEntryVerdict());
        $writer->writeStringValue('field', $this->getField());
        $writer->writeObjectValue('fieldValue', $this->getFieldValue());
        $writer->writeIntegerValue('httpStatus', $this->getHttpStatus());
        $writer->writeStringValue('kind', $this->getKind());
        $writer->writeDateTimeValue('leftAt', $this->getLeftAt());
        $writer->writeStringValue('notification', $this->getNotification());
        $writer->writeStringValue('outcome', $this->getOutcome());
        $writer->writeStringValue('pathId', $this->getPathId());
        $writer->writeDateTimeValue('reachedAt', $this->getReachedAt());
        $writer->writeStringValue('reason', $this->getReason());
        $writer->writeCollectionOfPrimitiveValues('recipientIds', $this->getRecipientIds());
        $writer->writeDateTimeValue('retryAt', $this->getRetryAt());
        $writer->writeStringValue('stepId', $this->getStepId());
        $writer->writeStringValue('targetAutomationId', $this->getTargetAutomationId());
        $writer->writeStringValue('wentOn', $this->getWentOn());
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
     * Sets the branchOutcomes property value. The truth of each Branch Condition, keyed by path ID.
     * @param EnrollmentTimelineStep_branchOutcomes|null $value Value to set for the branchOutcomes property.
    */
    public function setBranchOutcomes(?EnrollmentTimelineStep_branchOutcomes $value): void {
        $this->getBackingStore()->set('branchOutcomes', $value);
    }

    /**
     * Sets the deferralCause property value. What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
     * @param DeferralCause|null $value Value to set for the deferralCause property.
    */
    public function setDeferralCause(?DeferralCause $value): void {
        $this->getBackingStore()->set('deferralCause', $value);
    }

    /**
     * Sets the deferredSince property value. The deferredSince property
     * @param DateTime|null $value Value to set for the deferredSince property.
    */
    public function setDeferredSince(?DateTime $value): void {
        $this->getBackingStore()->set('deferredSince', $value);
    }

    /**
     * Sets the dueAt property value. The dueAt property
     * @param DateTime|null $value Value to set for the dueAt property.
    */
    public function setDueAt(?DateTime $value): void {
        $this->getBackingStore()->set('dueAt', $value);
    }

    /**
     * Sets the entryVerdict property value. The entryVerdict property
     * @param string|null $value Value to set for the entryVerdict property.
    */
    public function setEntryVerdict(?string $value): void {
        $this->getBackingStore()->set('entryVerdict', $value);
    }

    /**
     * Sets the field property value. The field property
     * @param string|null $value Value to set for the field property.
    */
    public function setField(?string $value): void {
        $this->getBackingStore()->set('field', $value);
    }

    /**
     * Sets the fieldValue property value. A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface's Go code has one type forit rather than one per field.
     * @param JsonObject|null $value Value to set for the fieldValue property.
    */
    public function setFieldValue(?JsonObject $value): void {
        $this->getBackingStore()->set('fieldValue', $value);
    }

    /**
     * Sets the httpStatus property value. The httpStatus property
     * @param int|null $value Value to set for the httpStatus property.
    */
    public function setHttpStatus(?int $value): void {
        $this->getBackingStore()->set('httpStatus', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param string|null $value Value to set for the kind property.
    */
    public function setKind(?string $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the leftAt property value. The leftAt property
     * @param DateTime|null $value Value to set for the leftAt property.
    */
    public function setLeftAt(?DateTime $value): void {
        $this->getBackingStore()->set('leftAt', $value);
    }

    /**
     * Sets the notification property value. The notification property
     * @param string|null $value Value to set for the notification property.
    */
    public function setNotification(?string $value): void {
        $this->getBackingStore()->set('notification', $value);
    }

    /**
     * Sets the outcome property value. The outcome property
     * @param string|null $value Value to set for the outcome property.
    */
    public function setOutcome(?string $value): void {
        $this->getBackingStore()->set('outcome', $value);
    }

    /**
     * Sets the pathId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @param string|null $value Value to set for the pathId property.
    */
    public function setPathId(?string $value): void {
        $this->getBackingStore()->set('pathId', $value);
    }

    /**
     * Sets the reachedAt property value. The reachedAt property
     * @param DateTime|null $value Value to set for the reachedAt property.
    */
    public function setReachedAt(?DateTime $value): void {
        $this->getBackingStore()->set('reachedAt', $value);
    }

    /**
     * Sets the reason property value. The reason property
     * @param string|null $value Value to set for the reason property.
    */
    public function setReason(?string $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

    /**
     * Sets the recipientIds property value. The recipientIds property
     * @param array<string>|null $value Value to set for the recipientIds property.
    */
    public function setRecipientIds(?array $value): void {
        $this->getBackingStore()->set('recipientIds', $value);
    }

    /**
     * Sets the retryAt property value. The retryAt property
     * @param DateTime|null $value Value to set for the retryAt property.
    */
    public function setRetryAt(?DateTime $value): void {
        $this->getBackingStore()->set('retryAt', $value);
    }

    /**
     * Sets the stepId property value. The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

    /**
     * Sets the targetAutomationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the targetAutomationId property.
    */
    public function setTargetAutomationId(?string $value): void {
        $this->getBackingStore()->set('targetAutomationId', $value);
    }

    /**
     * Sets the wentOn property value. Why a Wait until advanced immediately.
     * @param string|null $value Value to set for the wentOn property.
    */
    public function setWentOn(?string $value): void {
        $this->getBackingStore()->set('wentOn', $value);
    }

}
