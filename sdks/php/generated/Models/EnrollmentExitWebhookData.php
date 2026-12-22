<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

class EnrollmentExitWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EnrollmentExitWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EnrollmentExitWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EnrollmentExitWebhookData {
        return new EnrollmentExitWebhookData();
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
     * Gets the automationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getAutomationId(): ?string {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the automationVersion property value. The Automation version on which the Enrollment began.
     * @return int|null
    */
    public function getAutomationVersion(): ?int {
        $val = $this->getBackingStore()->get('automationVersion');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationVersion'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getContactId(): ?string {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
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
     * Gets the email property value. The email property
     * @return EnrollmentExitWebhookData_email|null
    */
    public function getEmail(): ?EnrollmentExitWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof EnrollmentExitWebhookData_email) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * Gets the enrollmentId property value. Matches the Enrollment across its beginning and terminal outcome.
     * @return string|null
    */
    public function getEnrollmentId(): ?string {
        $val = $this->getBackingStore()->get('enrollmentId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollmentId'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getStringValue()),
            'automationVersion' => fn(ParseNode $n) => $o->setAutomationVersion($n->getIntegerValue()),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'decidingAction' => fn(ParseNode $n) => $o->setDecidingAction($n->getStringValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([EnrollmentExitWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'enrollmentId' => fn(ParseNode $n) => $o->setEnrollmentId($n->getStringValue()),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getEnumValue(EnrollmentExitReason::class)),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
        ];
    }

    /**
     * Gets the reason property value. What exited an Enrollment before it completed.
     * @return EnrollmentExitReason|null
    */
    public function getReason(): ?EnrollmentExitReason {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || $val instanceof EnrollmentExitReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Gets the stepId property value. The last Step reached, when applicable.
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('automationId', $this->getAutomationId());
        $writer->writeIntegerValue('automationVersion', $this->getAutomationVersion());
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeStringValue('decidingAction', $this->getDecidingAction());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeStringValue('enrollmentId', $this->getEnrollmentId());
        $writer->writeEnumValue('reason', $this->getReason());
        $writer->writeStringValue('stepId', $this->getStepId());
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
     * Sets the automationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?string $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the automationVersion property value. The Automation version on which the Enrollment began.
     * @param int|null $value Value to set for the automationVersion property.
    */
    public function setAutomationVersion(?int $value): void {
        $this->getBackingStore()->set('automationVersion', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @param string|null $value Value to set for the decidingAction property.
    */
    public function setDecidingAction(?string $value): void {
        $this->getBackingStore()->set('decidingAction', $value);
    }

    /**
     * Sets the email property value. The email property
     * @param EnrollmentExitWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?EnrollmentExitWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the enrollmentId property value. Matches the Enrollment across its beginning and terminal outcome.
     * @param string|null $value Value to set for the enrollmentId property.
    */
    public function setEnrollmentId(?string $value): void {
        $this->getBackingStore()->set('enrollmentId', $value);
    }

    /**
     * Sets the reason property value. What exited an Enrollment before it completed.
     * @param EnrollmentExitReason|null $value Value to set for the reason property.
    */
    public function setReason(?EnrollmentExitReason $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

    /**
     * Sets the stepId property value. The last Step reached, when applicable.
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

}
