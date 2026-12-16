<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes ApplyTagStep, BranchStep, EmailStep, EndStep, EnrollStep, HttpStep, NotifyStep, RecordOptOutStep, RemoveTagStep, SetFieldStep, SmsStep, SplitStep, TelegramStep, WaitForEventStep, WaitStep, WaitUntilStep
*/
class AutomationStep implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationStep {
        $result = new AutomationStep();
        $mappingValueNode = $parseNode->getChildNode("type");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('apply_tag' === $mappingValue) {
                $result->setApplyTagStep(new ApplyTagStep());
            } else if ('branch' === $mappingValue) {
                $result->setBranchStep(new BranchStep());
            } else if ('email' === $mappingValue) {
                $result->setEmailStep(new EmailStep());
            } else if ('end' === $mappingValue) {
                $result->setEndStep(new EndStep());
            } else if ('enroll' === $mappingValue) {
                $result->setEnrollStep(new EnrollStep());
            } else if ('http' === $mappingValue) {
                $result->setHttpStep(new HttpStep());
            } else if ('notify' === $mappingValue) {
                $result->setNotifyStep(new NotifyStep());
            } else if ('record_opt_out' === $mappingValue) {
                $result->setRecordOptOutStep(new RecordOptOutStep());
            } else if ('remove_tag' === $mappingValue) {
                $result->setRemoveTagStep(new RemoveTagStep());
            } else if ('set_field' === $mappingValue) {
                $result->setSetFieldStep(new SetFieldStep());
            } else if ('sms' === $mappingValue) {
                $result->setSmsStep(new SmsStep());
            } else if ('split' === $mappingValue) {
                $result->setSplitStep(new SplitStep());
            } else if ('telegram' === $mappingValue) {
                $result->setTelegramStep(new TelegramStep());
            } else if ('wait_for_event' === $mappingValue) {
                $result->setWaitForEventStep(new WaitForEventStep());
            } else if ('wait' === $mappingValue) {
                $result->setWaitStep(new WaitStep());
            } else if ('wait_until' === $mappingValue) {
                $result->setWaitUntilStep(new WaitUntilStep());
            }
        }
        return $result;
    }

    /**
     * Gets the ApplyTagStep property value. Composed type representation for type ApplyTagStep
     * @return ApplyTagStep|null
    */
    public function getApplyTagStep(): ?ApplyTagStep {
        $val = $this->getBackingStore()->get('applyTagStep');
        if (is_null($val) || $val instanceof ApplyTagStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'applyTagStep'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the BranchStep property value. Composed type representation for type BranchStep
     * @return BranchStep|null
    */
    public function getBranchStep(): ?BranchStep {
        $val = $this->getBackingStore()->get('branchStep');
        if (is_null($val) || $val instanceof BranchStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'branchStep'");
    }

    /**
     * Gets the EmailStep property value. Composed type representation for type EmailStep
     * @return EmailStep|null
    */
    public function getEmailStep(): ?EmailStep {
        $val = $this->getBackingStore()->get('emailStep');
        if (is_null($val) || $val instanceof EmailStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailStep'");
    }

    /**
     * Gets the EndStep property value. Composed type representation for type EndStep
     * @return EndStep|null
    */
    public function getEndStep(): ?EndStep {
        $val = $this->getBackingStore()->get('endStep');
        if (is_null($val) || $val instanceof EndStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endStep'");
    }

    /**
     * Gets the EnrollStep property value. Composed type representation for type EnrollStep
     * @return EnrollStep|null
    */
    public function getEnrollStep(): ?EnrollStep {
        $val = $this->getBackingStore()->get('enrollStep');
        if (is_null($val) || $val instanceof EnrollStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollStep'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getApplyTagStep() !== null) {
            return $this->getApplyTagStep()->getFieldDeserializers();
        } else if ($this->getBranchStep() !== null) {
            return $this->getBranchStep()->getFieldDeserializers();
        } else if ($this->getEmailStep() !== null) {
            return $this->getEmailStep()->getFieldDeserializers();
        } else if ($this->getEndStep() !== null) {
            return $this->getEndStep()->getFieldDeserializers();
        } else if ($this->getEnrollStep() !== null) {
            return $this->getEnrollStep()->getFieldDeserializers();
        } else if ($this->getHttpStep() !== null) {
            return $this->getHttpStep()->getFieldDeserializers();
        } else if ($this->getNotifyStep() !== null) {
            return $this->getNotifyStep()->getFieldDeserializers();
        } else if ($this->getRecordOptOutStep() !== null) {
            return $this->getRecordOptOutStep()->getFieldDeserializers();
        } else if ($this->getRemoveTagStep() !== null) {
            return $this->getRemoveTagStep()->getFieldDeserializers();
        } else if ($this->getSetFieldStep() !== null) {
            return $this->getSetFieldStep()->getFieldDeserializers();
        } else if ($this->getSmsStep() !== null) {
            return $this->getSmsStep()->getFieldDeserializers();
        } else if ($this->getSplitStep() !== null) {
            return $this->getSplitStep()->getFieldDeserializers();
        } else if ($this->getTelegramStep() !== null) {
            return $this->getTelegramStep()->getFieldDeserializers();
        } else if ($this->getWaitForEventStep() !== null) {
            return $this->getWaitForEventStep()->getFieldDeserializers();
        } else if ($this->getWaitStep() !== null) {
            return $this->getWaitStep()->getFieldDeserializers();
        } else if ($this->getWaitUntilStep() !== null) {
            return $this->getWaitUntilStep()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the HttpStep property value. Composed type representation for type HttpStep
     * @return HttpStep|null
    */
    public function getHttpStep(): ?HttpStep {
        $val = $this->getBackingStore()->get('httpStep');
        if (is_null($val) || $val instanceof HttpStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpStep'");
    }

    /**
     * Gets the NotifyStep property value. Composed type representation for type NotifyStep
     * @return NotifyStep|null
    */
    public function getNotifyStep(): ?NotifyStep {
        $val = $this->getBackingStore()->get('notifyStep');
        if (is_null($val) || $val instanceof NotifyStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notifyStep'");
    }

    /**
     * Gets the RecordOptOutStep property value. Composed type representation for type RecordOptOutStep
     * @return RecordOptOutStep|null
    */
    public function getRecordOptOutStep(): ?RecordOptOutStep {
        $val = $this->getBackingStore()->get('recordOptOutStep');
        if (is_null($val) || $val instanceof RecordOptOutStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recordOptOutStep'");
    }

    /**
     * Gets the RemoveTagStep property value. Composed type representation for type RemoveTagStep
     * @return RemoveTagStep|null
    */
    public function getRemoveTagStep(): ?RemoveTagStep {
        $val = $this->getBackingStore()->get('removeTagStep');
        if (is_null($val) || $val instanceof RemoveTagStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'removeTagStep'");
    }

    /**
     * Gets the SetFieldStep property value. Composed type representation for type SetFieldStep
     * @return SetFieldStep|null
    */
    public function getSetFieldStep(): ?SetFieldStep {
        $val = $this->getBackingStore()->get('setFieldStep');
        if (is_null($val) || $val instanceof SetFieldStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldStep'");
    }

    /**
     * Gets the SmsStep property value. Composed type representation for type SmsStep
     * @return SmsStep|null
    */
    public function getSmsStep(): ?SmsStep {
        $val = $this->getBackingStore()->get('smsStep');
        if (is_null($val) || $val instanceof SmsStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsStep'");
    }

    /**
     * Gets the SplitStep property value. Composed type representation for type SplitStep
     * @return SplitStep|null
    */
    public function getSplitStep(): ?SplitStep {
        $val = $this->getBackingStore()->get('splitStep');
        if (is_null($val) || $val instanceof SplitStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'splitStep'");
    }

    /**
     * Gets the TelegramStep property value. Composed type representation for type TelegramStep
     * @return TelegramStep|null
    */
    public function getTelegramStep(): ?TelegramStep {
        $val = $this->getBackingStore()->get('telegramStep');
        if (is_null($val) || $val instanceof TelegramStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramStep'");
    }

    /**
     * Gets the WaitForEventStep property value. Composed type representation for type WaitForEventStep
     * @return WaitForEventStep|null
    */
    public function getWaitForEventStep(): ?WaitForEventStep {
        $val = $this->getBackingStore()->get('waitForEventStep');
        if (is_null($val) || $val instanceof WaitForEventStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitForEventStep'");
    }

    /**
     * Gets the WaitStep property value. Composed type representation for type WaitStep
     * @return WaitStep|null
    */
    public function getWaitStep(): ?WaitStep {
        $val = $this->getBackingStore()->get('waitStep');
        if (is_null($val) || $val instanceof WaitStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitStep'");
    }

    /**
     * Gets the WaitUntilStep property value. Composed type representation for type WaitUntilStep
     * @return WaitUntilStep|null
    */
    public function getWaitUntilStep(): ?WaitUntilStep {
        $val = $this->getBackingStore()->get('waitUntilStep');
        if (is_null($val) || $val instanceof WaitUntilStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilStep'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getApplyTagStep() !== null) {
            $writer->writeObjectValue(null, $this->getApplyTagStep());
        } else if ($this->getBranchStep() !== null) {
            $writer->writeObjectValue(null, $this->getBranchStep());
        } else if ($this->getEmailStep() !== null) {
            $writer->writeObjectValue(null, $this->getEmailStep());
        } else if ($this->getEndStep() !== null) {
            $writer->writeObjectValue(null, $this->getEndStep());
        } else if ($this->getEnrollStep() !== null) {
            $writer->writeObjectValue(null, $this->getEnrollStep());
        } else if ($this->getHttpStep() !== null) {
            $writer->writeObjectValue(null, $this->getHttpStep());
        } else if ($this->getNotifyStep() !== null) {
            $writer->writeObjectValue(null, $this->getNotifyStep());
        } else if ($this->getRecordOptOutStep() !== null) {
            $writer->writeObjectValue(null, $this->getRecordOptOutStep());
        } else if ($this->getRemoveTagStep() !== null) {
            $writer->writeObjectValue(null, $this->getRemoveTagStep());
        } else if ($this->getSetFieldStep() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldStep());
        } else if ($this->getSmsStep() !== null) {
            $writer->writeObjectValue(null, $this->getSmsStep());
        } else if ($this->getSplitStep() !== null) {
            $writer->writeObjectValue(null, $this->getSplitStep());
        } else if ($this->getTelegramStep() !== null) {
            $writer->writeObjectValue(null, $this->getTelegramStep());
        } else if ($this->getWaitForEventStep() !== null) {
            $writer->writeObjectValue(null, $this->getWaitForEventStep());
        } else if ($this->getWaitStep() !== null) {
            $writer->writeObjectValue(null, $this->getWaitStep());
        } else if ($this->getWaitUntilStep() !== null) {
            $writer->writeObjectValue(null, $this->getWaitUntilStep());
        }
    }

    /**
     * Sets the ApplyTagStep property value. Composed type representation for type ApplyTagStep
     * @param ApplyTagStep|null $value Value to set for the ApplyTagStep property.
    */
    public function setApplyTagStep(?ApplyTagStep $value): void {
        $this->getBackingStore()->set('applyTagStep', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the BranchStep property value. Composed type representation for type BranchStep
     * @param BranchStep|null $value Value to set for the BranchStep property.
    */
    public function setBranchStep(?BranchStep $value): void {
        $this->getBackingStore()->set('branchStep', $value);
    }

    /**
     * Sets the EmailStep property value. Composed type representation for type EmailStep
     * @param EmailStep|null $value Value to set for the EmailStep property.
    */
    public function setEmailStep(?EmailStep $value): void {
        $this->getBackingStore()->set('emailStep', $value);
    }

    /**
     * Sets the EndStep property value. Composed type representation for type EndStep
     * @param EndStep|null $value Value to set for the EndStep property.
    */
    public function setEndStep(?EndStep $value): void {
        $this->getBackingStore()->set('endStep', $value);
    }

    /**
     * Sets the EnrollStep property value. Composed type representation for type EnrollStep
     * @param EnrollStep|null $value Value to set for the EnrollStep property.
    */
    public function setEnrollStep(?EnrollStep $value): void {
        $this->getBackingStore()->set('enrollStep', $value);
    }

    /**
     * Sets the HttpStep property value. Composed type representation for type HttpStep
     * @param HttpStep|null $value Value to set for the HttpStep property.
    */
    public function setHttpStep(?HttpStep $value): void {
        $this->getBackingStore()->set('httpStep', $value);
    }

    /**
     * Sets the NotifyStep property value. Composed type representation for type NotifyStep
     * @param NotifyStep|null $value Value to set for the NotifyStep property.
    */
    public function setNotifyStep(?NotifyStep $value): void {
        $this->getBackingStore()->set('notifyStep', $value);
    }

    /**
     * Sets the RecordOptOutStep property value. Composed type representation for type RecordOptOutStep
     * @param RecordOptOutStep|null $value Value to set for the RecordOptOutStep property.
    */
    public function setRecordOptOutStep(?RecordOptOutStep $value): void {
        $this->getBackingStore()->set('recordOptOutStep', $value);
    }

    /**
     * Sets the RemoveTagStep property value. Composed type representation for type RemoveTagStep
     * @param RemoveTagStep|null $value Value to set for the RemoveTagStep property.
    */
    public function setRemoveTagStep(?RemoveTagStep $value): void {
        $this->getBackingStore()->set('removeTagStep', $value);
    }

    /**
     * Sets the SetFieldStep property value. Composed type representation for type SetFieldStep
     * @param SetFieldStep|null $value Value to set for the SetFieldStep property.
    */
    public function setSetFieldStep(?SetFieldStep $value): void {
        $this->getBackingStore()->set('setFieldStep', $value);
    }

    /**
     * Sets the SmsStep property value. Composed type representation for type SmsStep
     * @param SmsStep|null $value Value to set for the SmsStep property.
    */
    public function setSmsStep(?SmsStep $value): void {
        $this->getBackingStore()->set('smsStep', $value);
    }

    /**
     * Sets the SplitStep property value. Composed type representation for type SplitStep
     * @param SplitStep|null $value Value to set for the SplitStep property.
    */
    public function setSplitStep(?SplitStep $value): void {
        $this->getBackingStore()->set('splitStep', $value);
    }

    /**
     * Sets the TelegramStep property value. Composed type representation for type TelegramStep
     * @param TelegramStep|null $value Value to set for the TelegramStep property.
    */
    public function setTelegramStep(?TelegramStep $value): void {
        $this->getBackingStore()->set('telegramStep', $value);
    }

    /**
     * Sets the WaitForEventStep property value. Composed type representation for type WaitForEventStep
     * @param WaitForEventStep|null $value Value to set for the WaitForEventStep property.
    */
    public function setWaitForEventStep(?WaitForEventStep $value): void {
        $this->getBackingStore()->set('waitForEventStep', $value);
    }

    /**
     * Sets the WaitStep property value. Composed type representation for type WaitStep
     * @param WaitStep|null $value Value to set for the WaitStep property.
    */
    public function setWaitStep(?WaitStep $value): void {
        $this->getBackingStore()->set('waitStep', $value);
    }

    /**
     * Sets the WaitUntilStep property value. Composed type representation for type WaitUntilStep
     * @param WaitUntilStep|null $value Value to set for the WaitUntilStep property.
    */
    public function setWaitUntilStep(?WaitUntilStep $value): void {
        $this->getBackingStore()->set('waitUntilStep', $value);
    }

}
