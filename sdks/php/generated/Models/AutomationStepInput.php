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
 * Composed type wrapper for classes ApplyTagStepInput, BranchStepInput, EmailStepInput, EndStepInput, EnrollStepInput, HttpStepInput, NotifyStepInput, RecordOptOutStepInput, RemoveTagStepInput, SetFieldStepInput, SmsStepInput, SplitStepInput, TelegramStepInput, WaitForEventStepInput, WaitStepInput, WaitUntilStepInput
*/
class AutomationStepInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationStepInput {
        $result = new AutomationStepInput();
        $mappingValueNode = $parseNode->getChildNode("type");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('apply_tag' === $mappingValue) {
                $result->setApplyTagStepInput(new ApplyTagStepInput());
            } else if ('branch' === $mappingValue) {
                $result->setBranchStepInput(new BranchStepInput());
            } else if ('email' === $mappingValue) {
                $result->setEmailStepInput(new EmailStepInput());
            } else if ('end' === $mappingValue) {
                $result->setEndStepInput(new EndStepInput());
            } else if ('enroll' === $mappingValue) {
                $result->setEnrollStepInput(new EnrollStepInput());
            } else if ('http' === $mappingValue) {
                $result->setHttpStepInput(new HttpStepInput());
            } else if ('notify' === $mappingValue) {
                $result->setNotifyStepInput(new NotifyStepInput());
            } else if ('record_opt_out' === $mappingValue) {
                $result->setRecordOptOutStepInput(new RecordOptOutStepInput());
            } else if ('remove_tag' === $mappingValue) {
                $result->setRemoveTagStepInput(new RemoveTagStepInput());
            } else if ('set_field' === $mappingValue) {
                $result->setSetFieldStepInput(new SetFieldStepInput());
            } else if ('sms' === $mappingValue) {
                $result->setSmsStepInput(new SmsStepInput());
            } else if ('split' === $mappingValue) {
                $result->setSplitStepInput(new SplitStepInput());
            } else if ('telegram' === $mappingValue) {
                $result->setTelegramStepInput(new TelegramStepInput());
            } else if ('wait_for_event' === $mappingValue) {
                $result->setWaitForEventStepInput(new WaitForEventStepInput());
            } else if ('wait' === $mappingValue) {
                $result->setWaitStepInput(new WaitStepInput());
            } else if ('wait_until' === $mappingValue) {
                $result->setWaitUntilStepInput(new WaitUntilStepInput());
            }
        }
        return $result;
    }

    /**
     * Gets the ApplyTagStepInput property value. Composed type representation for type ApplyTagStepInput
     * @return ApplyTagStepInput|null
    */
    public function getApplyTagStepInput(): ?ApplyTagStepInput {
        $val = $this->getBackingStore()->get('applyTagStepInput');
        if (is_null($val) || $val instanceof ApplyTagStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'applyTagStepInput'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the BranchStepInput property value. Composed type representation for type BranchStepInput
     * @return BranchStepInput|null
    */
    public function getBranchStepInput(): ?BranchStepInput {
        $val = $this->getBackingStore()->get('branchStepInput');
        if (is_null($val) || $val instanceof BranchStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'branchStepInput'");
    }

    /**
     * Gets the EmailStepInput property value. Composed type representation for type EmailStepInput
     * @return EmailStepInput|null
    */
    public function getEmailStepInput(): ?EmailStepInput {
        $val = $this->getBackingStore()->get('emailStepInput');
        if (is_null($val) || $val instanceof EmailStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailStepInput'");
    }

    /**
     * Gets the EndStepInput property value. Composed type representation for type EndStepInput
     * @return EndStepInput|null
    */
    public function getEndStepInput(): ?EndStepInput {
        $val = $this->getBackingStore()->get('endStepInput');
        if (is_null($val) || $val instanceof EndStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endStepInput'");
    }

    /**
     * Gets the EnrollStepInput property value. Composed type representation for type EnrollStepInput
     * @return EnrollStepInput|null
    */
    public function getEnrollStepInput(): ?EnrollStepInput {
        $val = $this->getBackingStore()->get('enrollStepInput');
        if (is_null($val) || $val instanceof EnrollStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollStepInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getApplyTagStepInput() !== null) {
            return $this->getApplyTagStepInput()->getFieldDeserializers();
        } else if ($this->getBranchStepInput() !== null) {
            return $this->getBranchStepInput()->getFieldDeserializers();
        } else if ($this->getEmailStepInput() !== null) {
            return $this->getEmailStepInput()->getFieldDeserializers();
        } else if ($this->getEndStepInput() !== null) {
            return $this->getEndStepInput()->getFieldDeserializers();
        } else if ($this->getEnrollStepInput() !== null) {
            return $this->getEnrollStepInput()->getFieldDeserializers();
        } else if ($this->getHttpStepInput() !== null) {
            return $this->getHttpStepInput()->getFieldDeserializers();
        } else if ($this->getNotifyStepInput() !== null) {
            return $this->getNotifyStepInput()->getFieldDeserializers();
        } else if ($this->getRecordOptOutStepInput() !== null) {
            return $this->getRecordOptOutStepInput()->getFieldDeserializers();
        } else if ($this->getRemoveTagStepInput() !== null) {
            return $this->getRemoveTagStepInput()->getFieldDeserializers();
        } else if ($this->getSetFieldStepInput() !== null) {
            return $this->getSetFieldStepInput()->getFieldDeserializers();
        } else if ($this->getSmsStepInput() !== null) {
            return $this->getSmsStepInput()->getFieldDeserializers();
        } else if ($this->getSplitStepInput() !== null) {
            return $this->getSplitStepInput()->getFieldDeserializers();
        } else if ($this->getTelegramStepInput() !== null) {
            return $this->getTelegramStepInput()->getFieldDeserializers();
        } else if ($this->getWaitForEventStepInput() !== null) {
            return $this->getWaitForEventStepInput()->getFieldDeserializers();
        } else if ($this->getWaitStepInput() !== null) {
            return $this->getWaitStepInput()->getFieldDeserializers();
        } else if ($this->getWaitUntilStepInput() !== null) {
            return $this->getWaitUntilStepInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the HttpStepInput property value. Composed type representation for type HttpStepInput
     * @return HttpStepInput|null
    */
    public function getHttpStepInput(): ?HttpStepInput {
        $val = $this->getBackingStore()->get('httpStepInput');
        if (is_null($val) || $val instanceof HttpStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpStepInput'");
    }

    /**
     * Gets the NotifyStepInput property value. Composed type representation for type NotifyStepInput
     * @return NotifyStepInput|null
    */
    public function getNotifyStepInput(): ?NotifyStepInput {
        $val = $this->getBackingStore()->get('notifyStepInput');
        if (is_null($val) || $val instanceof NotifyStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notifyStepInput'");
    }

    /**
     * Gets the RecordOptOutStepInput property value. Composed type representation for type RecordOptOutStepInput
     * @return RecordOptOutStepInput|null
    */
    public function getRecordOptOutStepInput(): ?RecordOptOutStepInput {
        $val = $this->getBackingStore()->get('recordOptOutStepInput');
        if (is_null($val) || $val instanceof RecordOptOutStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recordOptOutStepInput'");
    }

    /**
     * Gets the RemoveTagStepInput property value. Composed type representation for type RemoveTagStepInput
     * @return RemoveTagStepInput|null
    */
    public function getRemoveTagStepInput(): ?RemoveTagStepInput {
        $val = $this->getBackingStore()->get('removeTagStepInput');
        if (is_null($val) || $val instanceof RemoveTagStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'removeTagStepInput'");
    }

    /**
     * Gets the SetFieldStepInput property value. Composed type representation for type SetFieldStepInput
     * @return SetFieldStepInput|null
    */
    public function getSetFieldStepInput(): ?SetFieldStepInput {
        $val = $this->getBackingStore()->get('setFieldStepInput');
        if (is_null($val) || $val instanceof SetFieldStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldStepInput'");
    }

    /**
     * Gets the SmsStepInput property value. Composed type representation for type SmsStepInput
     * @return SmsStepInput|null
    */
    public function getSmsStepInput(): ?SmsStepInput {
        $val = $this->getBackingStore()->get('smsStepInput');
        if (is_null($val) || $val instanceof SmsStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsStepInput'");
    }

    /**
     * Gets the SplitStepInput property value. Composed type representation for type SplitStepInput
     * @return SplitStepInput|null
    */
    public function getSplitStepInput(): ?SplitStepInput {
        $val = $this->getBackingStore()->get('splitStepInput');
        if (is_null($val) || $val instanceof SplitStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'splitStepInput'");
    }

    /**
     * Gets the TelegramStepInput property value. Composed type representation for type TelegramStepInput
     * @return TelegramStepInput|null
    */
    public function getTelegramStepInput(): ?TelegramStepInput {
        $val = $this->getBackingStore()->get('telegramStepInput');
        if (is_null($val) || $val instanceof TelegramStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegramStepInput'");
    }

    /**
     * Gets the WaitForEventStepInput property value. Composed type representation for type WaitForEventStepInput
     * @return WaitForEventStepInput|null
    */
    public function getWaitForEventStepInput(): ?WaitForEventStepInput {
        $val = $this->getBackingStore()->get('waitForEventStepInput');
        if (is_null($val) || $val instanceof WaitForEventStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitForEventStepInput'");
    }

    /**
     * Gets the WaitStepInput property value. Composed type representation for type WaitStepInput
     * @return WaitStepInput|null
    */
    public function getWaitStepInput(): ?WaitStepInput {
        $val = $this->getBackingStore()->get('waitStepInput');
        if (is_null($val) || $val instanceof WaitStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitStepInput'");
    }

    /**
     * Gets the WaitUntilStepInput property value. Composed type representation for type WaitUntilStepInput
     * @return WaitUntilStepInput|null
    */
    public function getWaitUntilStepInput(): ?WaitUntilStepInput {
        $val = $this->getBackingStore()->get('waitUntilStepInput');
        if (is_null($val) || $val instanceof WaitUntilStepInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilStepInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getApplyTagStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getApplyTagStepInput());
        } else if ($this->getBranchStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getBranchStepInput());
        } else if ($this->getEmailStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getEmailStepInput());
        } else if ($this->getEndStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getEndStepInput());
        } else if ($this->getEnrollStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getEnrollStepInput());
        } else if ($this->getHttpStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getHttpStepInput());
        } else if ($this->getNotifyStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getNotifyStepInput());
        } else if ($this->getRecordOptOutStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getRecordOptOutStepInput());
        } else if ($this->getRemoveTagStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getRemoveTagStepInput());
        } else if ($this->getSetFieldStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldStepInput());
        } else if ($this->getSmsStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getSmsStepInput());
        } else if ($this->getSplitStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getSplitStepInput());
        } else if ($this->getTelegramStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getTelegramStepInput());
        } else if ($this->getWaitForEventStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitForEventStepInput());
        } else if ($this->getWaitStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitStepInput());
        } else if ($this->getWaitUntilStepInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitUntilStepInput());
        }
    }

    /**
     * Sets the ApplyTagStepInput property value. Composed type representation for type ApplyTagStepInput
     * @param ApplyTagStepInput|null $value Value to set for the ApplyTagStepInput property.
    */
    public function setApplyTagStepInput(?ApplyTagStepInput $value): void {
        $this->getBackingStore()->set('applyTagStepInput', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the BranchStepInput property value. Composed type representation for type BranchStepInput
     * @param BranchStepInput|null $value Value to set for the BranchStepInput property.
    */
    public function setBranchStepInput(?BranchStepInput $value): void {
        $this->getBackingStore()->set('branchStepInput', $value);
    }

    /**
     * Sets the EmailStepInput property value. Composed type representation for type EmailStepInput
     * @param EmailStepInput|null $value Value to set for the EmailStepInput property.
    */
    public function setEmailStepInput(?EmailStepInput $value): void {
        $this->getBackingStore()->set('emailStepInput', $value);
    }

    /**
     * Sets the EndStepInput property value. Composed type representation for type EndStepInput
     * @param EndStepInput|null $value Value to set for the EndStepInput property.
    */
    public function setEndStepInput(?EndStepInput $value): void {
        $this->getBackingStore()->set('endStepInput', $value);
    }

    /**
     * Sets the EnrollStepInput property value. Composed type representation for type EnrollStepInput
     * @param EnrollStepInput|null $value Value to set for the EnrollStepInput property.
    */
    public function setEnrollStepInput(?EnrollStepInput $value): void {
        $this->getBackingStore()->set('enrollStepInput', $value);
    }

    /**
     * Sets the HttpStepInput property value. Composed type representation for type HttpStepInput
     * @param HttpStepInput|null $value Value to set for the HttpStepInput property.
    */
    public function setHttpStepInput(?HttpStepInput $value): void {
        $this->getBackingStore()->set('httpStepInput', $value);
    }

    /**
     * Sets the NotifyStepInput property value. Composed type representation for type NotifyStepInput
     * @param NotifyStepInput|null $value Value to set for the NotifyStepInput property.
    */
    public function setNotifyStepInput(?NotifyStepInput $value): void {
        $this->getBackingStore()->set('notifyStepInput', $value);
    }

    /**
     * Sets the RecordOptOutStepInput property value. Composed type representation for type RecordOptOutStepInput
     * @param RecordOptOutStepInput|null $value Value to set for the RecordOptOutStepInput property.
    */
    public function setRecordOptOutStepInput(?RecordOptOutStepInput $value): void {
        $this->getBackingStore()->set('recordOptOutStepInput', $value);
    }

    /**
     * Sets the RemoveTagStepInput property value. Composed type representation for type RemoveTagStepInput
     * @param RemoveTagStepInput|null $value Value to set for the RemoveTagStepInput property.
    */
    public function setRemoveTagStepInput(?RemoveTagStepInput $value): void {
        $this->getBackingStore()->set('removeTagStepInput', $value);
    }

    /**
     * Sets the SetFieldStepInput property value. Composed type representation for type SetFieldStepInput
     * @param SetFieldStepInput|null $value Value to set for the SetFieldStepInput property.
    */
    public function setSetFieldStepInput(?SetFieldStepInput $value): void {
        $this->getBackingStore()->set('setFieldStepInput', $value);
    }

    /**
     * Sets the SmsStepInput property value. Composed type representation for type SmsStepInput
     * @param SmsStepInput|null $value Value to set for the SmsStepInput property.
    */
    public function setSmsStepInput(?SmsStepInput $value): void {
        $this->getBackingStore()->set('smsStepInput', $value);
    }

    /**
     * Sets the SplitStepInput property value. Composed type representation for type SplitStepInput
     * @param SplitStepInput|null $value Value to set for the SplitStepInput property.
    */
    public function setSplitStepInput(?SplitStepInput $value): void {
        $this->getBackingStore()->set('splitStepInput', $value);
    }

    /**
     * Sets the TelegramStepInput property value. Composed type representation for type TelegramStepInput
     * @param TelegramStepInput|null $value Value to set for the TelegramStepInput property.
    */
    public function setTelegramStepInput(?TelegramStepInput $value): void {
        $this->getBackingStore()->set('telegramStepInput', $value);
    }

    /**
     * Sets the WaitForEventStepInput property value. Composed type representation for type WaitForEventStepInput
     * @param WaitForEventStepInput|null $value Value to set for the WaitForEventStepInput property.
    */
    public function setWaitForEventStepInput(?WaitForEventStepInput $value): void {
        $this->getBackingStore()->set('waitForEventStepInput', $value);
    }

    /**
     * Sets the WaitStepInput property value. Composed type representation for type WaitStepInput
     * @param WaitStepInput|null $value Value to set for the WaitStepInput property.
    */
    public function setWaitStepInput(?WaitStepInput $value): void {
        $this->getBackingStore()->set('waitStepInput', $value);
    }

    /**
     * Sets the WaitUntilStepInput property value. Composed type representation for type WaitUntilStepInput
     * @param WaitUntilStepInput|null $value Value to set for the WaitUntilStepInput property.
    */
    public function setWaitUntilStepInput(?WaitUntilStepInput $value): void {
        $this->getBackingStore()->set('waitUntilStepInput', $value);
    }

}
