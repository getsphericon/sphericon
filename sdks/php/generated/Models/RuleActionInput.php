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
 * Composed type wrapper for classes ApplyTagActionInput, EnrollActionInput, HttpActionInput, NotifyActionInput, RecordOptOutActionInput, RemoveTagActionInput, SetFieldActionInput
*/
class RuleActionInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleActionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleActionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleActionInput {
        $result = new RuleActionInput();
        $mappingValueNode = $parseNode->getChildNode("type");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('apply_tag' === $mappingValue) {
                $result->setApplyTagActionInput(new ApplyTagActionInput());
            } else if ('enroll' === $mappingValue) {
                $result->setEnrollActionInput(new EnrollActionInput());
            } else if ('http' === $mappingValue) {
                $result->setHttpActionInput(new HttpActionInput());
            } else if ('notify' === $mappingValue) {
                $result->setNotifyActionInput(new NotifyActionInput());
            } else if ('record_opt_out' === $mappingValue) {
                $result->setRecordOptOutActionInput(new RecordOptOutActionInput());
            } else if ('remove_tag' === $mappingValue) {
                $result->setRemoveTagActionInput(new RemoveTagActionInput());
            } else if ('set_field' === $mappingValue) {
                $result->setSetFieldActionInput(new SetFieldActionInput());
            }
        }
        return $result;
    }

    /**
     * Gets the ApplyTagActionInput property value. Composed type representation for type ApplyTagActionInput
     * @return ApplyTagActionInput|null
    */
    public function getApplyTagActionInput(): ?ApplyTagActionInput {
        $val = $this->getBackingStore()->get('applyTagActionInput');
        if (is_null($val) || $val instanceof ApplyTagActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'applyTagActionInput'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the EnrollActionInput property value. Composed type representation for type EnrollActionInput
     * @return EnrollActionInput|null
    */
    public function getEnrollActionInput(): ?EnrollActionInput {
        $val = $this->getBackingStore()->get('enrollActionInput');
        if (is_null($val) || $val instanceof EnrollActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollActionInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getApplyTagActionInput() !== null) {
            return $this->getApplyTagActionInput()->getFieldDeserializers();
        } else if ($this->getEnrollActionInput() !== null) {
            return $this->getEnrollActionInput()->getFieldDeserializers();
        } else if ($this->getHttpActionInput() !== null) {
            return $this->getHttpActionInput()->getFieldDeserializers();
        } else if ($this->getNotifyActionInput() !== null) {
            return $this->getNotifyActionInput()->getFieldDeserializers();
        } else if ($this->getRecordOptOutActionInput() !== null) {
            return $this->getRecordOptOutActionInput()->getFieldDeserializers();
        } else if ($this->getRemoveTagActionInput() !== null) {
            return $this->getRemoveTagActionInput()->getFieldDeserializers();
        } else if ($this->getSetFieldActionInput() !== null) {
            return $this->getSetFieldActionInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the HttpActionInput property value. Composed type representation for type HttpActionInput
     * @return HttpActionInput|null
    */
    public function getHttpActionInput(): ?HttpActionInput {
        $val = $this->getBackingStore()->get('httpActionInput');
        if (is_null($val) || $val instanceof HttpActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpActionInput'");
    }

    /**
     * Gets the NotifyActionInput property value. Composed type representation for type NotifyActionInput
     * @return NotifyActionInput|null
    */
    public function getNotifyActionInput(): ?NotifyActionInput {
        $val = $this->getBackingStore()->get('notifyActionInput');
        if (is_null($val) || $val instanceof NotifyActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notifyActionInput'");
    }

    /**
     * Gets the RecordOptOutActionInput property value. Composed type representation for type RecordOptOutActionInput
     * @return RecordOptOutActionInput|null
    */
    public function getRecordOptOutActionInput(): ?RecordOptOutActionInput {
        $val = $this->getBackingStore()->get('recordOptOutActionInput');
        if (is_null($val) || $val instanceof RecordOptOutActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recordOptOutActionInput'");
    }

    /**
     * Gets the RemoveTagActionInput property value. Composed type representation for type RemoveTagActionInput
     * @return RemoveTagActionInput|null
    */
    public function getRemoveTagActionInput(): ?RemoveTagActionInput {
        $val = $this->getBackingStore()->get('removeTagActionInput');
        if (is_null($val) || $val instanceof RemoveTagActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'removeTagActionInput'");
    }

    /**
     * Gets the SetFieldActionInput property value. Composed type representation for type SetFieldActionInput
     * @return SetFieldActionInput|null
    */
    public function getSetFieldActionInput(): ?SetFieldActionInput {
        $val = $this->getBackingStore()->get('setFieldActionInput');
        if (is_null($val) || $val instanceof SetFieldActionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldActionInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getApplyTagActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getApplyTagActionInput());
        } else if ($this->getEnrollActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getEnrollActionInput());
        } else if ($this->getHttpActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getHttpActionInput());
        } else if ($this->getNotifyActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getNotifyActionInput());
        } else if ($this->getRecordOptOutActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getRecordOptOutActionInput());
        } else if ($this->getRemoveTagActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getRemoveTagActionInput());
        } else if ($this->getSetFieldActionInput() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldActionInput());
        }
    }

    /**
     * Sets the ApplyTagActionInput property value. Composed type representation for type ApplyTagActionInput
     * @param ApplyTagActionInput|null $value Value to set for the ApplyTagActionInput property.
    */
    public function setApplyTagActionInput(?ApplyTagActionInput $value): void {
        $this->getBackingStore()->set('applyTagActionInput', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the EnrollActionInput property value. Composed type representation for type EnrollActionInput
     * @param EnrollActionInput|null $value Value to set for the EnrollActionInput property.
    */
    public function setEnrollActionInput(?EnrollActionInput $value): void {
        $this->getBackingStore()->set('enrollActionInput', $value);
    }

    /**
     * Sets the HttpActionInput property value. Composed type representation for type HttpActionInput
     * @param HttpActionInput|null $value Value to set for the HttpActionInput property.
    */
    public function setHttpActionInput(?HttpActionInput $value): void {
        $this->getBackingStore()->set('httpActionInput', $value);
    }

    /**
     * Sets the NotifyActionInput property value. Composed type representation for type NotifyActionInput
     * @param NotifyActionInput|null $value Value to set for the NotifyActionInput property.
    */
    public function setNotifyActionInput(?NotifyActionInput $value): void {
        $this->getBackingStore()->set('notifyActionInput', $value);
    }

    /**
     * Sets the RecordOptOutActionInput property value. Composed type representation for type RecordOptOutActionInput
     * @param RecordOptOutActionInput|null $value Value to set for the RecordOptOutActionInput property.
    */
    public function setRecordOptOutActionInput(?RecordOptOutActionInput $value): void {
        $this->getBackingStore()->set('recordOptOutActionInput', $value);
    }

    /**
     * Sets the RemoveTagActionInput property value. Composed type representation for type RemoveTagActionInput
     * @param RemoveTagActionInput|null $value Value to set for the RemoveTagActionInput property.
    */
    public function setRemoveTagActionInput(?RemoveTagActionInput $value): void {
        $this->getBackingStore()->set('removeTagActionInput', $value);
    }

    /**
     * Sets the SetFieldActionInput property value. Composed type representation for type SetFieldActionInput
     * @param SetFieldActionInput|null $value Value to set for the SetFieldActionInput property.
    */
    public function setSetFieldActionInput(?SetFieldActionInput $value): void {
        $this->getBackingStore()->set('setFieldActionInput', $value);
    }

}
