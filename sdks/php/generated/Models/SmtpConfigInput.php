<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * SMTP credentials
*/
class SmtpConfigInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SmtpConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SmtpConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SmtpConfigInput {
        return new SmtpConfigInput();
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
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromName' => fn(ParseNode $n) => $o->setFromName($n->getObjectValue([SmtpConfigInput_fromName::class, 'createFromDiscriminatorValue'])),
            'host' => fn(ParseNode $n) => $o->setHost($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SmtpConfigInput_kind::class)),
            'password' => fn(ParseNode $n) => $o->setPassword($n->getObjectValue([SmtpConfigInput_password::class, 'createFromDiscriminatorValue'])),
            'port' => fn(ParseNode $n) => $o->setPort($n->getIntegerValue()),
            'username' => fn(ParseNode $n) => $o->setUsername($n->getObjectValue([SmtpConfigInput_username::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the from property value. The from property
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the fromName property value. The fromName property
     * @return SmtpConfigInput_fromName|null
    */
    public function getFromName(): ?SmtpConfigInput_fromName {
        $val = $this->getBackingStore()->get('fromName');
        if (is_null($val) || $val instanceof SmtpConfigInput_fromName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromName'");
    }

    /**
     * Gets the host property value. The server's host name
     * @return string|null
    */
    public function getHost(): ?string {
        $val = $this->getBackingStore()->get('host');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'host'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return SmtpConfigInput_kind|null
    */
    public function getKind(): ?SmtpConfigInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SmtpConfigInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the password property value. The password property
     * @return SmtpConfigInput_password|null
    */
    public function getPassword(): ?SmtpConfigInput_password {
        $val = $this->getBackingStore()->get('password');
        if (is_null($val) || $val instanceof SmtpConfigInput_password) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'password'");
    }

    /**
     * Gets the port property value. The port property
     * @return int|null
    */
    public function getPort(): ?int {
        $val = $this->getBackingStore()->get('port');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'port'");
    }

    /**
     * Gets the username property value. The username property
     * @return SmtpConfigInput_username|null
    */
    public function getUsername(): ?SmtpConfigInput_username {
        $val = $this->getBackingStore()->get('username');
        if (is_null($val) || $val instanceof SmtpConfigInput_username) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'username'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeObjectValue('fromName', $this->getFromName());
        $writer->writeStringValue('host', $this->getHost());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('password', $this->getPassword());
        $writer->writeIntegerValue('port', $this->getPort());
        $writer->writeObjectValue('username', $this->getUsername());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the from property value. The from property
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromName property value. The fromName property
     * @param SmtpConfigInput_fromName|null $value Value to set for the fromName property.
    */
    public function setFromName(?SmtpConfigInput_fromName $value): void {
        $this->getBackingStore()->set('fromName', $value);
    }

    /**
     * Sets the host property value. The server's host name
     * @param string|null $value Value to set for the host property.
    */
    public function setHost(?string $value): void {
        $this->getBackingStore()->set('host', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param SmtpConfigInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?SmtpConfigInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the password property value. The password property
     * @param SmtpConfigInput_password|null $value Value to set for the password property.
    */
    public function setPassword(?SmtpConfigInput_password $value): void {
        $this->getBackingStore()->set('password', $value);
    }

    /**
     * Sets the port property value. The port property
     * @param int|null $value Value to set for the port property.
    */
    public function setPort(?int $value): void {
        $this->getBackingStore()->set('port', $value);
    }

    /**
     * Sets the username property value. The username property
     * @param SmtpConfigInput_username|null $value Value to set for the username property.
    */
    public function setUsername(?SmtpConfigInput_username $value): void {
        $this->getBackingStore()->set('username', $value);
    }

}
