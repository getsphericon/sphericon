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
 * One Step on the previewed path.
*/
class PathPreviewStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PathPreviewStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PathPreviewStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PathPreviewStep {
        return new PathPreviewStep();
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
     * Gets the branchOutcomes property value. The branchOutcomes property
     * @return PathPreviewStep_branchOutcomes|null
    */
    public function getBranchOutcomes(): ?PathPreviewStep_branchOutcomes {
        $val = $this->getBackingStore()->get('branchOutcomes');
        if (is_null($val) || $val instanceof PathPreviewStep_branchOutcomes) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'branchOutcomes'");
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
     * Gets the effectReason property value. Why an Enroll, Set field or Notify step would be skipped.
     * @return StepSkipReason|null
    */
    public function getEffectReason(): ?StepSkipReason {
        $val = $this->getBackingStore()->get('effectReason');
        if (is_null($val) || $val instanceof StepSkipReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'effectReason'");
    }

    /**
     * Gets the entryVerdict property value. What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step's skip reason says why).
     * @return EntryVerdict|null
    */
    public function getEntryVerdict(): ?EntryVerdict {
        $val = $this->getBackingStore()->get('entryVerdict');
        if (is_null($val) || $val instanceof EntryVerdict) {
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
            'branchOutcomes' => fn(ParseNode $n) => $o->setBranchOutcomes($n->getObjectValue([PathPreviewStep_branchOutcomes::class, 'createFromDiscriminatorValue'])),
            'dueAt' => fn(ParseNode $n) => $o->setDueAt($n->getDateTimeValue()),
            'effectReason' => fn(ParseNode $n) => $o->setEffectReason($n->getEnumValue(StepSkipReason::class)),
            'entryVerdict' => fn(ParseNode $n) => $o->setEntryVerdict($n->getEnumValue(EntryVerdict::class)),
            'field' => fn(ParseNode $n) => $o->setField($n->getStringValue()),
            'fieldValue' => fn(ParseNode $n) => $o->setFieldValue($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'httpHost' => fn(ParseNode $n) => $o->setHttpHost($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AutomationStepKind::class)),
            'notification' => fn(ParseNode $n) => $o->setNotification($n->getStringValue()),
            'pathId' => fn(ParseNode $n) => $o->setPathId($n->getStringValue()),
            'reachedAt' => fn(ParseNode $n) => $o->setReachedAt($n->getDateTimeValue()),
            'recipientIds' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setRecipientIds($val);
            },
            'send' => fn(ParseNode $n) => $o->setSend($n->getObjectValue([PathPreviewSend::class, 'createFromDiscriminatorValue'])),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
            'targetAutomationId' => fn(ParseNode $n) => $o->setTargetAutomationId($n->getStringValue()),
            'wentOn' => fn(ParseNode $n) => $o->setWentOn($n->getEnumValue(WaitUntilWentOn::class)),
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
     * Gets the httpHost property value. The httpHost property
     * @return string|null
    */
    public function getHttpHost(): ?string {
        $val = $this->getBackingStore()->get('httpHost');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpHost'");
    }

    /**
     * Gets the kind property value. A Step's kind: its `type` in the automation.
     * @return AutomationStepKind|null
    */
    public function getKind(): ?AutomationStepKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AutomationStepKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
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
     * Gets the send property value. The message and sending verdict a send Step would have.
     * @return PathPreviewSend|null
    */
    public function getSend(): ?PathPreviewSend {
        $val = $this->getBackingStore()->get('send');
        if (is_null($val) || $val instanceof PathPreviewSend) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'send'");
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
     * Gets the wentOn property value. Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
     * @return WaitUntilWentOn|null
    */
    public function getWentOn(): ?WaitUntilWentOn {
        $val = $this->getBackingStore()->get('wentOn');
        if (is_null($val) || $val instanceof WaitUntilWentOn) {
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
        $writer->writeDateTimeValue('dueAt', $this->getDueAt());
        $writer->writeEnumValue('effectReason', $this->getEffectReason());
        $writer->writeEnumValue('entryVerdict', $this->getEntryVerdict());
        $writer->writeStringValue('field', $this->getField());
        $writer->writeObjectValue('fieldValue', $this->getFieldValue());
        $writer->writeStringValue('httpHost', $this->getHttpHost());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('notification', $this->getNotification());
        $writer->writeStringValue('pathId', $this->getPathId());
        $writer->writeDateTimeValue('reachedAt', $this->getReachedAt());
        $writer->writeCollectionOfPrimitiveValues('recipientIds', $this->getRecipientIds());
        $writer->writeObjectValue('send', $this->getSend());
        $writer->writeStringValue('stepId', $this->getStepId());
        $writer->writeStringValue('targetAutomationId', $this->getTargetAutomationId());
        $writer->writeEnumValue('wentOn', $this->getWentOn());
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
     * Sets the branchOutcomes property value. The branchOutcomes property
     * @param PathPreviewStep_branchOutcomes|null $value Value to set for the branchOutcomes property.
    */
    public function setBranchOutcomes(?PathPreviewStep_branchOutcomes $value): void {
        $this->getBackingStore()->set('branchOutcomes', $value);
    }

    /**
     * Sets the dueAt property value. The dueAt property
     * @param DateTime|null $value Value to set for the dueAt property.
    */
    public function setDueAt(?DateTime $value): void {
        $this->getBackingStore()->set('dueAt', $value);
    }

    /**
     * Sets the effectReason property value. Why an Enroll, Set field or Notify step would be skipped.
     * @param StepSkipReason|null $value Value to set for the effectReason property.
    */
    public function setEffectReason(?StepSkipReason $value): void {
        $this->getBackingStore()->set('effectReason', $value);
    }

    /**
     * Sets the entryVerdict property value. What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step's skip reason says why).
     * @param EntryVerdict|null $value Value to set for the entryVerdict property.
    */
    public function setEntryVerdict(?EntryVerdict $value): void {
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
     * Sets the httpHost property value. The httpHost property
     * @param string|null $value Value to set for the httpHost property.
    */
    public function setHttpHost(?string $value): void {
        $this->getBackingStore()->set('httpHost', $value);
    }

    /**
     * Sets the kind property value. A Step's kind: its `type` in the automation.
     * @param AutomationStepKind|null $value Value to set for the kind property.
    */
    public function setKind(?AutomationStepKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the notification property value. The notification property
     * @param string|null $value Value to set for the notification property.
    */
    public function setNotification(?string $value): void {
        $this->getBackingStore()->set('notification', $value);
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
     * Sets the recipientIds property value. The recipientIds property
     * @param array<string>|null $value Value to set for the recipientIds property.
    */
    public function setRecipientIds(?array $value): void {
        $this->getBackingStore()->set('recipientIds', $value);
    }

    /**
     * Sets the send property value. The message and sending verdict a send Step would have.
     * @param PathPreviewSend|null $value Value to set for the send property.
    */
    public function setSend(?PathPreviewSend $value): void {
        $this->getBackingStore()->set('send', $value);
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
     * Sets the wentOn property value. Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
     * @param WaitUntilWentOn|null $value Value to set for the wentOn property.
    */
    public function setWentOn(?WaitUntilWentOn $value): void {
        $this->getBackingStore()->set('wentOn', $value);
    }

}
