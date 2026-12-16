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
 * Composed type wrapper for classes ApplyTagAction, EnrollAction, HttpAction, NotifyAction, RecordOptOutAction, RemoveTagAction, SetFieldAction
*/
class RuleAction implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleAction and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleAction
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleAction {
        $result = new RuleAction();
        $mappingValueNode = $parseNode->getChildNode("type");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('apply_tag' === $mappingValue) {
                $result->setApplyTagAction(new ApplyTagAction());
            } else if ('enroll' === $mappingValue) {
                $result->setEnrollAction(new EnrollAction());
            } else if ('http' === $mappingValue) {
                $result->setHttpAction(new HttpAction());
            } else if ('notify' === $mappingValue) {
                $result->setNotifyAction(new NotifyAction());
            } else if ('record_opt_out' === $mappingValue) {
                $result->setRecordOptOutAction(new RecordOptOutAction());
            } else if ('remove_tag' === $mappingValue) {
                $result->setRemoveTagAction(new RemoveTagAction());
            } else if ('set_field' === $mappingValue) {
                $result->setSetFieldAction(new SetFieldAction());
            }
        }
        return $result;
    }

    /**
     * Gets the ApplyTagAction property value. Composed type representation for type ApplyTagAction
     * @return ApplyTagAction|null
    */
    public function getApplyTagAction(): ?ApplyTagAction {
        $val = $this->getBackingStore()->get('applyTagAction');
        if (is_null($val) || $val instanceof ApplyTagAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'applyTagAction'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the EnrollAction property value. Composed type representation for type EnrollAction
     * @return EnrollAction|null
    */
    public function getEnrollAction(): ?EnrollAction {
        $val = $this->getBackingStore()->get('enrollAction');
        if (is_null($val) || $val instanceof EnrollAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollAction'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getApplyTagAction() !== null) {
            return $this->getApplyTagAction()->getFieldDeserializers();
        } else if ($this->getEnrollAction() !== null) {
            return $this->getEnrollAction()->getFieldDeserializers();
        } else if ($this->getHttpAction() !== null) {
            return $this->getHttpAction()->getFieldDeserializers();
        } else if ($this->getNotifyAction() !== null) {
            return $this->getNotifyAction()->getFieldDeserializers();
        } else if ($this->getRecordOptOutAction() !== null) {
            return $this->getRecordOptOutAction()->getFieldDeserializers();
        } else if ($this->getRemoveTagAction() !== null) {
            return $this->getRemoveTagAction()->getFieldDeserializers();
        } else if ($this->getSetFieldAction() !== null) {
            return $this->getSetFieldAction()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the HttpAction property value. Composed type representation for type HttpAction
     * @return HttpAction|null
    */
    public function getHttpAction(): ?HttpAction {
        $val = $this->getBackingStore()->get('httpAction');
        if (is_null($val) || $val instanceof HttpAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'httpAction'");
    }

    /**
     * Gets the NotifyAction property value. Composed type representation for type NotifyAction
     * @return NotifyAction|null
    */
    public function getNotifyAction(): ?NotifyAction {
        $val = $this->getBackingStore()->get('notifyAction');
        if (is_null($val) || $val instanceof NotifyAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notifyAction'");
    }

    /**
     * Gets the RecordOptOutAction property value. Composed type representation for type RecordOptOutAction
     * @return RecordOptOutAction|null
    */
    public function getRecordOptOutAction(): ?RecordOptOutAction {
        $val = $this->getBackingStore()->get('recordOptOutAction');
        if (is_null($val) || $val instanceof RecordOptOutAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recordOptOutAction'");
    }

    /**
     * Gets the RemoveTagAction property value. Composed type representation for type RemoveTagAction
     * @return RemoveTagAction|null
    */
    public function getRemoveTagAction(): ?RemoveTagAction {
        $val = $this->getBackingStore()->get('removeTagAction');
        if (is_null($val) || $val instanceof RemoveTagAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'removeTagAction'");
    }

    /**
     * Gets the SetFieldAction property value. Composed type representation for type SetFieldAction
     * @return SetFieldAction|null
    */
    public function getSetFieldAction(): ?SetFieldAction {
        $val = $this->getBackingStore()->get('setFieldAction');
        if (is_null($val) || $val instanceof SetFieldAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldAction'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getApplyTagAction() !== null) {
            $writer->writeObjectValue(null, $this->getApplyTagAction());
        } else if ($this->getEnrollAction() !== null) {
            $writer->writeObjectValue(null, $this->getEnrollAction());
        } else if ($this->getHttpAction() !== null) {
            $writer->writeObjectValue(null, $this->getHttpAction());
        } else if ($this->getNotifyAction() !== null) {
            $writer->writeObjectValue(null, $this->getNotifyAction());
        } else if ($this->getRecordOptOutAction() !== null) {
            $writer->writeObjectValue(null, $this->getRecordOptOutAction());
        } else if ($this->getRemoveTagAction() !== null) {
            $writer->writeObjectValue(null, $this->getRemoveTagAction());
        } else if ($this->getSetFieldAction() !== null) {
            $writer->writeObjectValue(null, $this->getSetFieldAction());
        }
    }

    /**
     * Sets the ApplyTagAction property value. Composed type representation for type ApplyTagAction
     * @param ApplyTagAction|null $value Value to set for the ApplyTagAction property.
    */
    public function setApplyTagAction(?ApplyTagAction $value): void {
        $this->getBackingStore()->set('applyTagAction', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the EnrollAction property value. Composed type representation for type EnrollAction
     * @param EnrollAction|null $value Value to set for the EnrollAction property.
    */
    public function setEnrollAction(?EnrollAction $value): void {
        $this->getBackingStore()->set('enrollAction', $value);
    }

    /**
     * Sets the HttpAction property value. Composed type representation for type HttpAction
     * @param HttpAction|null $value Value to set for the HttpAction property.
    */
    public function setHttpAction(?HttpAction $value): void {
        $this->getBackingStore()->set('httpAction', $value);
    }

    /**
     * Sets the NotifyAction property value. Composed type representation for type NotifyAction
     * @param NotifyAction|null $value Value to set for the NotifyAction property.
    */
    public function setNotifyAction(?NotifyAction $value): void {
        $this->getBackingStore()->set('notifyAction', $value);
    }

    /**
     * Sets the RecordOptOutAction property value. Composed type representation for type RecordOptOutAction
     * @param RecordOptOutAction|null $value Value to set for the RecordOptOutAction property.
    */
    public function setRecordOptOutAction(?RecordOptOutAction $value): void {
        $this->getBackingStore()->set('recordOptOutAction', $value);
    }

    /**
     * Sets the RemoveTagAction property value. Composed type representation for type RemoveTagAction
     * @param RemoveTagAction|null $value Value to set for the RemoveTagAction property.
    */
    public function setRemoveTagAction(?RemoveTagAction $value): void {
        $this->getBackingStore()->set('removeTagAction', $value);
    }

    /**
     * Sets the SetFieldAction property value. Composed type representation for type SetFieldAction
     * @param SetFieldAction|null $value Value to set for the SetFieldAction property.
    */
    public function setSetFieldAction(?SetFieldAction $value): void {
        $this->getBackingStore()->set('setFieldAction', $value);
    }

}
